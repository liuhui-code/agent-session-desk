"""Resume a connector file in bounded parallel ranges; URL remains in memory."""
from concurrent.futures import ThreadPoolExecutor
import hashlib
import json
from pathlib import Path
import urllib.request
import zipfile


def resume(url, prefix, parts, archive, size, expected):
    prefix_data = prefix.read_bytes()
    assert len(prefix_data) < size
    identity = {'size': size, 'sha256': expected, 'prefix_size': len(prefix_data),
                'prefix_sha256': hashlib.sha256(prefix_data).hexdigest()}
    parts.mkdir(exist_ok=True)
    state = parts / 'identity.json'
    if state.exists():
        assert json.loads(state.read_text()) == identity
    else:
        state.write_text(json.dumps(identity))
    count = 16
    width = (size - len(prefix_data) + count - 1) // count
    ranges = [(i, start, min(size, start + width) - 1)
              for i, start in enumerate(range(len(prefix_data), size, width))]
    def part(spec):
        i, start, end = spec
        path = parts / str(i)
        receipt = parts / (str(i) + '.json')
        if path.exists() and receipt.exists():
            saved = json.loads(receipt.read_text())
            assert saved['start'] == start and saved['end'] == end
            assert path.stat().st_size == end - start + 1
            assert hashlib.sha256(path.read_bytes()).hexdigest() == saved['sha256']
            return saved
        req = urllib.request.Request(url, headers={'Range': 'bytes=' + str(start) + '-' + str(end)})
        with urllib.request.urlopen(req, timeout=90) as response:
            assert response.status == 206
            assert response.headers.get('Content-Range') == 'bytes ' + str(start) + '-' + str(end) + '/' + str(size)
            data = response.read(end - start + 2)
            assert len(data) == end - start + 1
        path.write_bytes(data)
        result = {'index': i, 'start': start, 'end': end, 'size': len(data),
                  'sha256': hashlib.sha256(data).hexdigest()}
        receipt.write_text(json.dumps(result))
        print('Verified connector segment ' + str(i + 1) + '/' + str(len(ranges)), flush=True)
        return result
    with ThreadPoolExecutor(max_workers=count) as pool:
        receipts = list(pool.map(part, ranges))
    h = hashlib.sha256()
    with archive.open('xb') as f:
        h.update(prefix_data)
        f.write(prefix_data)
        for i, _, _ in ranges:
            data = (parts / str(i)).read_bytes()
            h.update(data)
            f.write(data)
    assert archive.stat().st_size == size and h.hexdigest() == expected
    return dict(identity, segments=receipts, transport='GitHub connector file; ranged resume; URL not retained')


def extract(archive, root):
    with zipfile.ZipFile(archive) as z:
        names = z.namelist()
        assert len(names) == len(set(names)) == 6
        for info in z.infolist():
            assert Path(info.filename).name == info.filename and info.filename not in {'.', '..'}
            assert (info.external_attr >> 16) & 0o170000 != 0o120000
        root.mkdir()
        z.extractall(root)
