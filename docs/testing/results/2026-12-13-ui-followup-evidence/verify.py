"""Check archived evidence integrity; never execute a product test."""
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
        for private in (b'liu xun yuan', b'/Users/liuhui/', b'BEGIN PRIVATE KEY'):
            assert private not in data, entry['file']


def read(name):
    return gzip.decompress((base / (name + '.gz')).read_bytes()).decode()


def doc(name):
    return json.loads(read(name))


sources = doc('source-fingerprints.json')
assert len(sources) == index['source_files'] == 1108
for name, expected in sources.items():
    assert hashlib.sha256((repo / name).read_bytes()).hexdigest() == expected, name
checks = doc('local/checks.json')
assert len(checks) == 8 and all(x['exit'] == 0 for x in checks)
for name in ('unit', 'race'):
    item = next(x for x in checks if x['name'] == name)
    assert item['tests'] == {'pass': 2955, 'fail': 0, 'skip': 243}
    assert item['top_level'] == {'pass': 1267, 'fail': 0, 'skip': 186}
assert doc('local/sandbox-checks.json')[0]['exit'] == 1
assert 'operation not permitted' in read('local/sandbox-unit.log')
assert 'size:9,31' in read('local/split-red.log')
assert 'want tab_2' in read('local/number-red.log')
assert 'Alt+2 reactivated' in read('local/alt-red.log')
assert doc('windows/native-final-exit.json')['exit'] == 0
native = read('windows/native-final.log')
assert native.count('--- PASS:') == 7 and '--- SKIP:' not in native
models = doc('windows/windows-models-final-exit.json')
assert models == {'top_pass': 526, 'all_pass': 1430, 'fail': 0, 'all_skip': 10, 'exit': 0, 'top_skip': 10}
assert doc('windows/windows-models-exit.json')['fail'] == 20
flow = doc('windows/desktop4/result.json')
assert flow['result'] == 'passed' and [x['exit'] for x in flow['exit_codes']] == [0]
assert (flow['clicks'], flow['keys'], flow['texts'], flow['captures']) == (8, 14, 7, 8)
assert (flow['wheels'], flow['drags'], flow['drag_moves']) == (2, 1, 16)
assert len(flow['layouts']) == 12 and flow['native_widths'][0]['actual'] == flow['native_widths'][0]['expected'] == 125
assert flow['recreated']['old_session'] != flow['recreated']['new_session']
assert flow['recreated']['old_run'] != flow['recreated']['new_run']
assert flow['recreated']['title'] == 'tab_2'
assert all(x == 1 for x in flow['input_counts'].values())
for phase in ('desktop', 'desktop2', 'desktop3'):
    assert doc('windows/' + phase + '/result.json')['result'] == 'failed'
delivery = doc('windows/demo-delivery.json')
assert delivery['result'] == 'delivered' and delivery['namespace_unchanged']
assert delivery['background_runtime_identities_unchanged']
assert delivery['background_runtime_count_before'] == delivery['background_runtime_count_after'] == 3
assert delivery['data_files_written'] == delivery['data_files_read'] == 0
cleanup = doc('windows/cleanup-final.json')
assert len(cleanup['removed_exact_tasks']) == 10 and cleanup['tasks_absent']
assert cleanup['registered_original_shells'] == 9 and cleanup['original_shells_remaining'] == 0
assert not cleanup['private_images_remaining'] and cleanup['native_shared_runtime_image_matches'] == 0
assert cleanup['forced_idle_test_hosts'] == cleanup['forced_product_or_shell_ends'] == 0
assert all(x['count'] == 0 for x in cleanup['namespace_counts'])
hashes = json.loads((base / 'local-artifact-hashes.json').read_text())
windows = doc('windows/windows-fingerprints.json')['files']
assert windows['ui-final.test.exe'] == hashes['ui-final.test.exe']
assert windows['asd-fixture.exe'] == hashes['asd-fixture.exe']
assert windows['package3/asd.exe'] == delivery['program_sha256'] == '4ea9e69ba76380acb33b93ae3cfe1bdc56d30327d6a4682651b91bcae6440f70'
assert windows['package3/terminal-runtime/psmux.exe'] == '6cabe8e3d36b08064b1bb533c220e83d6be26445bbd47288f78eab7e7aae6ef6'
print('Verified: 7 native checks, Windows UI 526/1430 + 10 skips, actual four-item desktop, delivery and exact cleanup; failures preserved.')
