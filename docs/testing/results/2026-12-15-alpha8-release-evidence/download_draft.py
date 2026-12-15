"""Read back the six owned draft assets and compare to the verified candidate."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import json
from pathlib import Path
import subprocess

from gh_ranges import download


def main(release_id, candidate, directory, output):
    endpoint = 'repos/liuhui-code/agent-session-desk/releases/' + str(release_id)
    data = json.loads(subprocess.check_output(['gh', 'api', endpoint]))
    assert data['id'] == release_id and data['draft'] and data['prerelease']
    expected = json.loads(candidate.read_text())
    assert data['tag_name'] == expected['tag']
    assert len(data['assets']) == 6
    assert {a['name'] for a in data['assets']} == set(expected['assets'])
    directory.mkdir(exist_ok=True)
    def fetch(asset):
        name = asset['name']
        assert Path(name).name == name
        baseline = expected['assets'][name]
        assert asset['state'] == 'uploaded' and asset['size'] == baseline['size']
        assert asset['digest'] == 'sha256:' + baseline['sha256']
        if (directory / name).exists():
            from verify_assets import digest
            assert (directory / name).stat().st_size == asset['size']
            assert digest(directory / name) == baseline['sha256']
            return name, dict(baseline, asset_id=asset['id'], cached_verified=True)
        result = download('repos/liuhui-code/agent-session-desk/releases/assets/' + str(asset['id']),
                          asset['size'], baseline['sha256'], directory / name,
                          'application/octet-stream')
        return name, dict(result, asset_id=asset['id'])
    with ThreadPoolExecutor(max_workers=3) as pool:
        assets = dict(pool.map(fetch, data['assets']))
    output.write_text(json.dumps({'release_id': release_id, 'tag': data['tag_name'],
                                 'assets': assets}, indent=2) + '\n')
    print(json.dumps({'verified': True, 'release_id': release_id, 'files': len(assets)}))


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('release_id', type=int)
    parser.add_argument('candidate', type=Path)
    parser.add_argument('directory', type=Path)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    main(args.release_id, args.candidate, args.directory, args.output)
