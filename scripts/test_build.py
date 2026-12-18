import gzip
import io
import json
import os
import shutil
import subprocess
import tempfile
import unittest
import urllib.error
from contextlib import chdir
from pathlib import Path
from unittest.mock import patch

from source_snapshot import snapshot
from verify_products import decode_geoip

ROOT = Path(__file__).resolve().parents[1]


class Response(io.BytesIO):
    status = 200
    url = 'https://example.org/list'


class Build(unittest.TestCase):
    def test_snapshot_reuse_and_failure(self):
        with tempfile.TemporaryDirectory() as tmp, chdir(tmp):
            entry = {'action': 'add', 'type': 'text', 'args': {'uri': Response.url, 'name': 'cn'}}
            cfg = {'input': [entry, entry], 'output': [{'type': 'maxmindMMDB', 'args': {'overwriteList': ['cn']}}]}
            Path('config.json').write_text(json.dumps(cfg))
            with patch('urllib.request.urlopen', return_value=Response(b'1.1.1.0/24\n')) as fetch:
                snapshot()
                self.assertEqual(fetch.call_count, 1)
            path = Path('config.snapshot.json')
            inputs = json.loads(path.read_text())['input']
            self.assertEqual([item['args']['uri'] for item in inputs], ['data/snapshots/0.input'] * 2)
            saved = {p: p.read_bytes() for p in Path('.').rglob('*') if p.is_file()}
            for failure in (urllib.error.URLError('offline'), b'', b'invalid address'):
                with self.subTest(failure=failure), patch('time.sleep'), patch('urllib.request.urlopen') as fetch:
                    if isinstance(failure, bytes):
                        fetch.return_value = Response(failure)
                    else:
                        fetch.side_effect = failure
                    with self.assertRaises((ValueError, urllib.error.URLError)):
                        snapshot()
                    self.assertEqual(fetch.call_count, 1 if isinstance(failure, bytes) else 3)
                    self.assertEqual(saved, {p: p.read_bytes() for p in Path('.').rglob('*') if p.is_file()})

    def test_packed_dat_networks(self):
        def wire(field, raw):
            return bytes([field * 8 + 2, len(raw)]) + raw

        def decode(ip, bits):
            prefix = bytes([bits]) if bits < 128 else bytes([bits, 1])
            record = wire(1, ip) + b'\x10' + prefix
            path.write_bytes(wire(1, wire(1, b'TEST') + wire(2, record)))
            return decode_geoip(path)['TEST'].intervals

        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / 'geoip.dat'
            for size, family in ((4, 4), (16, 6)):
                high = 2 ** (8 * size) - 1
                self.assertEqual(decode(bytes(size), 0)[family], [(0, high)])
                self.assertEqual(decode(b'\xff' * size, size * 8)[family], [(high, high)])
                with self.assertRaises(ValueError):
                    decode(b'\xff' * size, size * 8 - 1)
                with self.assertRaises(ValueError):
                    decode(bytes(size), size * 8 + 1)
            with self.assertRaises(ValueError):
                decode(b'abc', 16)

    @unittest.skipUnless(shutil.which('bash'), 'needs bash')
    def test_failed_refresh_keeps_previous_gzip_and_redacts_errors(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / 'scripts').mkdir()
            script = root / 'scripts/fetch-data.sh'
            shutil.copyfile(ROOT / 'scripts/fetch-data.sh', script)
            path = root / 'data/ipinfo/country.csv.gz'
            path.parent.mkdir(parents=True)
            previous = gzip.compress(os.urandom(110000))
            path.write_bytes(previous)
            fake = root / 'curl'
            fake.write_text('''#!/usr/bin/env bash
set -eu
[[ "$*" != *"example-secret"* ]] || exit 3
while [[ $1 != -o ]]; do shift; done
printf 'private error body' > "$2"
echo '200 1 0.2 https://example.org/e?token=example-secret'
''', newline='\n')
            fake.chmod(0o755)
            env = {**os.environ, 'IPINFO_TOKEN': 'example-secret'}
            result = subprocess.run(['bash', '-c', 'PATH="$PWD:$PATH" bash scripts/fetch-data.sh --force'],
                                    cwd=root, env=env, capture_output=True, text=True)
            self.assertNotEqual(result.returncode, 0)
            self.assertIn('Invalid response', result.stderr)
            self.assertNotIn('private error body', result.stdout + result.stderr)
            self.assertNotIn('example-secret', result.stdout + result.stderr)
            self.assertEqual(path.read_bytes(), previous)
            self.assertEqual(list(path.parent.iterdir()), [path])
