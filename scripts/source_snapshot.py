"""Snapshot remote service inputs once and validate source ranges independently."""
from __future__ import annotations
import bisect
import csv
import gzip
import hashlib
import ipaddress
import json
import re
import sys
import urllib.request
import urllib.error
import time
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from tempfile import TemporaryDirectory
from urllib.parse import urlsplit
from verify_mmdb_vs_source import strip_jsonc

PRIVATE = ('0.0.0.0/8 10.0.0.0/8 100.64.0.0/10 127.0.0.0/8 169.254.0.0/16 '
           '172.16.0.0/12 192.0.0.0/24 192.0.2.0/24 192.88.99.0/24 192.168.0.0/16 '
           '198.18.0.0/15 198.51.100.0/24 203.0.113.0/24 224.0.0.0/4 240.0.0.0/4 '
           '255.255.255.255/32 ::/128 ::1/128 fc00::/7 ff00::/8 fe80::/10').split()


def config(path):
    return json.loads(strip_jsonc(Path(path).read_text(encoding='utf-8')))


def ranges(path):
    """TSV: reject malformed/mixed-family/reversed intervals; ASN 0 is unassigned."""
    with gzip.open(path, 'rt', encoding='utf-8') as stream:
        previous = None
        count = 0
        for row in csv.reader(stream, delimiter='\t'):
            if not row or row[0].startswith('#'):
                continue
            if len(row) < 5:
                raise ValueError(f'{path}: short ASN row')
            lo, hi = ipaddress.ip_address(row[0]), ipaddress.ip_address(row[1])
            asn = int(row[2])
            if lo.version != hi.version or int(lo) > int(hi) or not 0 <= asn <= 4294967295:
                raise ValueError(f'{path}: invalid ASN interval')
            if previous is not None and int(lo) <= previous:
                raise ValueError(f'{path}: unsorted/overlapping ASN intervals')
            previous = int(hi)
            count += 1
            yield lo, hi, str(asn), row[4].strip()
        if count == 0:
            raise ValueError(f'{path}: empty ASN source')
        print(f'{path} ASN rows={count}')


class Networks:
    def __init__(self):
        self.intervals = {4: [], 6: []}
        self.starts = {}

    def add_range(self, lo, hi):
        if lo.version != hi.version or int(lo) > int(hi):
            raise ValueError('invalid IP interval')
        self.intervals[lo.version].append((int(lo), int(hi)))

    def add(self, raw, only=''):
        net = ipaddress.ip_network(raw, strict=False)
        if only and only.lower() != f'ipv{net.version}':
            return
        self.add_range(net.network_address, net.broadcast_address)

    def finish(self):
        for family, intervals in self.intervals.items():
            merged = []
            for lo, hi in sorted(intervals):
                if merged and lo <= merged[-1][1] + 1:
                    merged[-1] = (merged[-1][0], max(hi, merged[-1][1]))
                else:
                    merged.append((lo, hi))
            self.intervals[family] = merged
            self.starts[family] = [lo for lo, _ in merged]
        return self

    def contains(self, ip):
        pos = bisect.bisect_right(self.starts[ip.version], int(ip)) - 1
        return pos >= 0 and int(ip) <= self.intervals[ip.version][pos][1]


def json_prefixes(data, expression):
    # Deliberately support the reviewed config grammar and fail on unknown paths.
    if expression in ('addresses', 'ipv6_addresses'):
        return data[expression]
    match = re.fullmatch(r'(prefixes|ipv6_prefixes)\.#(?:(\(service=="CLOUDFRONT"\))#)?\.(\w+)', expression)
    if not match:
        raise ValueError(f'unsupported JSON path: {expression}')
    array, filter_, key = match.groups()
    return [item[key] for item in data[array] if key in item and (not filter_ or item.get('service') == 'CLOUDFRONT')]


def load_overrides(config_path):
    cfg = config(config_path)
    outputs = [x for x in cfg['output'] if x['type'].lower() == 'maxmindmmdb']
    order = [x.upper() for x in outputs[0]['args']['overwriteList']]
    nets = {name: Networks() for name in order}
    for entry in cfg['input']:
        kind, args = entry['type'].lower(), entry.get('args', {})
        if entry['action'] != 'add':
            raise ValueError('source verifier supports add-only snapshot configurations')
        only = args.get('onlyIPType', '')
        if kind == 'ipinfocountrycsv':
            with gzip.open(args['uri'], 'rt', encoding='utf-8') as stream:
                reader = csv.DictReader(stream)
                if not {'start_ip', 'end_ip', 'country'} <= set(reader.fieldnames or []):
                    raise ValueError('missing country CSV columns')
                counts = {4: 0, 6: 0}
                for row in reader:
                    try:
                        lo, hi = ipaddress.ip_address(row['start_ip']), ipaddress.ip_address(row['end_ip'])
                    except ValueError:
                        raise ValueError(f'invalid country address at line {reader.line_num}') from None
                    if lo.version != hi.version or int(lo) > int(hi):
                        raise ValueError('invalid country interval')
                    code = row['country'].strip().upper()
                    if code not in ('', '-') and not re.fullmatch('[A-Z]{2}', code):
                        raise ValueError('invalid country code')
                    if code in nets:
                        nets[code].add_range(lo, hi)
                    counts[lo.version] += 1
                if not any(counts.values()):
                    raise ValueError('empty country CSV')
                print(f'IPinfo country rows={sum(counts.values())} IPv4={counts[4]} IPv6={counts[6]}')
        elif kind == 'iptoasn':
            wanted = {}
            for name, asns in args['wantedList'].items():
                for asn in asns:
                    wanted.setdefault(asn.removeprefix('AS'), []).append(name.upper())
            for path in (args['ipv4'], args['ipv6']):
                for lo, hi, asn, _ in ranges(path):
                    for name in wanted.get(asn, []):
                        if name in nets:
                            nets[name].add_range(lo, hi)
        elif kind in ('text', 'json'):
            name = args['name'].upper()
            if name not in nets:
                continue
            path = args.get('uri')
            if path and path.startswith(('http:', 'https:')):
                raise ValueError('use config.snapshot.json: verifier must not refetch live sources')
            if kind == 'json':
                data = json.loads(Path(path).read_text())
                prefixes = [prefix for expr in args['jsonPath'] for prefix in json_prefixes(data, expr)]
            else:
                prefixes = list(args.get('ipOrCIDR', []))
                if path:
                    prefixes += [re.split(r'#|//|/\*', x)[0].strip() for x in Path(path).read_text().splitlines()]
            usable = [x for x in prefixes if x]
            if not usable:
                raise ValueError(f'empty service source: {name}')
            for prefix in usable:
                nets[name].add(prefix, only)
            print(f'{name} {Path(path).name if path else "inline"} prefixes={len(usable)}')
        elif kind == 'private':
            for prefix in PRIVATE:
                nets['PRIVATE'].add(prefix, only)
        else:
            raise ValueError(f'unsupported source type: {kind}')
    for net in nets.values():
        net.finish()
    return order, nets


def expected_code(ip, source_code, order, networks):
    for code in reversed(order):
        if networks[code].contains(ip):
            return code
    return source_code


def download(item):
    uri, path = item
    request = urllib.request.Request(uri, headers={
        'User-Agent': 'laincat-GeoIP/1.0 (+https://github.com/laincat/GeoIP)',
    })
    start = time.monotonic()
    for attempt in range(3):
        try:
            with urllib.request.urlopen(request, timeout=60) as response:
                if response.status != 200:
                    raise ValueError(f'unexpected HTTP status {response.status}')
                data = response.read(64 * 1024 * 1024 + 1)
                host = urlsplit(response.url).hostname
            break
        except urllib.error.HTTPError as error:
            if error.code < 500 or attempt == 2:
                raise
        except (urllib.error.URLError, TimeoutError):
            if attempt == 2:
                raise
        time.sleep(3)
    if not data or len(data) > 64 * 1024 * 1024:
        raise ValueError('empty/oversized service response')
    path.write_bytes(data)
    print(f'{path.name} {host} HTTP 200 bytes={len(data)} attempts={attempt + 1} '
          f'seconds={time.monotonic() - start:.3f}', flush=True)


def snapshot():
    cfg = config('config.json')
    directory = Path('data/snapshots')
    directory.mkdir(parents=True, exist_ok=True)
    with TemporaryDirectory(dir=directory.parent) as tmp:
        paths = {}
        references = []
        for n, entry in enumerate(cfg['input']):
            args = entry.get('args', {})
            uri = args.get('uri', '')
            if uri.startswith('https://'):
                path = paths.setdefault(uri, Path(tmp) / f'{n}.input')
                args['uri'] = str(path)
                references.append((args, path.name))
        with ThreadPoolExecutor(max_workers=4) as pool:
            list(pool.map(download, paths.items()))

        staged = Path(tmp) / 'config.snapshot.json'
        staged.write_text(json.dumps(cfg))
        load_overrides(staged)
        for args, name in references:
            args['uri'] = (directory / name).as_posix()
        staged.write_text(json.dumps(cfg, indent=2) + '\n')
        for path in paths.values():
            path.replace(directory / path.name)
        staged.replace(staged.name)


def manifest():
    paths = [Path('config.snapshot.json'), Path('config-asn.json'), Path('data/rules-revision')]
    for directory in ('data/ipinfo', 'data/iptoasn', 'data/snapshots', 'data/dlc', 'data/geosite-raw'):
        paths.extend(p for p in Path(directory).rglob('*') if p.is_file())
    for name in ('go.mod', 'go.sum'):
        paths.append(Path('data/v2fly-domain-list') / name)
    result = {}
    for path in sorted(paths):
        with path.open('rb') as stream:
            result[path.as_posix()] = hashlib.file_digest(stream, 'sha256').hexdigest()
    result['compiler_revision'] = 'dd4e3c080cee602512768e8109f89fafaa94b8ca'
    result['rules_revision'] = Path('data/rules-revision').read_text().strip()
    Path('output/inputs.json').write_text(json.dumps(result, sort_keys=True, indent=2) + '\n')


if __name__ == '__main__':
    {'snapshot': snapshot, 'manifest': manifest}[sys.argv[1]]()
