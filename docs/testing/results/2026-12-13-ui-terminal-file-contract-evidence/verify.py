"""Verify bounded layout evidence; this does not execute a Windows test."""
import gzip
import hashlib
import json
from pathlib import Path

base = Path(__file__).resolve().parent
repo = base.parents[3]
index = json.loads((base / 'index.json').read_text())
for entry in index['entries']:
    stored = (base / entry['file']).read_bytes()
    assert hashlib.sha256(stored).hexdigest() == entry['stored_sha256'], entry['file']
    data = gzip.decompress(stored) if entry['file'].endswith('.gz') else stored
    assert hashlib.sha256(data).hexdigest() == entry['public_sha256'], entry['file']
    assert len(data) == entry['public_bytes']
    if entry['file'].endswith('.gz'):
        assert b'liu xun yuan' not in data
        assert b'/Users/liuhui/' not in data


def read(name):
    return gzip.decompress((base / (name + '.gz')).read_bytes()).decode()


def document(name):
    return json.loads(read(name))


sources = document('source-fingerprints.json')
assert len(sources) == index['source_files'] == 1097
for name, expected in sources.items():
    assert hashlib.sha256((repo / name).read_bytes()).hexdigest() == expected, name
checks = document('local/checks.json')
assert len(checks) == 8 and all(x['exit'] == 0 for x in checks)
for name in ('unit', 'race'):
    result = next(x for x in checks if x['name'] == name)
    assert result['tests'] == {'pass': 2942, 'fail': 0, 'skip': 243}
red, green = read('local/native-red.log'), read('local/native-green.log')
assert red.count('exact_cells=false') == 3 and red.count('during=0x7') == 4
assert green.count('exact_cells=true') == 4 and green.count('during=0xf') == 4
assert document('windows/native-green-exit.json')['exit'] == 0
flow = document('windows/desktop6/result.json')
assert (flow['clicks'], flow['keys'], flow['texts'], flow['captures']) == (20, 7, 7, 16)
assert len(flow['layouts']) == 17
assert flow['result'] == 'failed' and [x['exit'] for x in flow['exit_codes']] == [0, 1]
assert len(flow['stops']) == 3 and all(x['exit'] == 0 for x in flow['stops'])
delivery = document('windows/demo-delivery.json')
assert delivery['result'] == 'delivered' and delivery['namespace_unchanged']
assert delivery['background_runtime_identities_unchanged']
assert delivery['background_runtime_count_before'] == delivery['background_runtime_count_after'] == 2
assert delivery['data_files_written'] == delivery['data_files_read'] == 0
cleanup = document('windows/cleanup-final.json')
assert len(cleanup['removed_exact_tasks']) == 9 and cleanup['tasks_absent']
assert cleanup['original_shells_remaining'] == cleanup['private_package_images_remaining'] == 0
assert cleanup['forced_idle_test_hosts'] == 1 and cleanup['forced_product_or_shell_ends'] == 0
print('Evidence verified: native RED/GREEN, 17 layout phases, second-exit failure preserved, demo delivered, cleanup recorded.')
