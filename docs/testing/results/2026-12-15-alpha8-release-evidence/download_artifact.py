"""Bounded artifact download via gh; no tokens or redirect URLs are exposed."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import hashlib
import json
from pathlib import Path, PurePosixPath
import subprocess
import tempfile
import zipfile


def download(artifact_id, size, expected, directory, output):
    endpoint = "repos/liuhui-code/agent-session-desk/actions/artifacts/" + str(artifact_id) + "/zip"
    count = 8
    width = (size + count - 1) // count
    ranges = [(i, i * width, min(size, (i + 1) * width) - 1) for i in range(count) if i * width < size]
    with tempfile.TemporaryDirectory(prefix="asd-artifact-parts-") as temp:
        def part(spec):
            i, start, end = spec
            response = subprocess.run(["gh", "api", endpoint, "--method", "GET", "--include", "-H",
                                       "Range: bytes=" + str(start) + "-" + str(end)],
                                      stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=300)
            if response.returncode:
                raise RuntimeError("Artifact segment " + str(i) + " failed; gh exit " + str(response.returncode))
            header, sep, body = response.stdout.partition(b"\r\n\r\n")
            if not sep:
                header, sep, body = response.stdout.partition(b"\n\n")
            lines = header.decode("latin1").splitlines()
            headers = dict((k.strip().lower(), v.strip()) for line in lines[1:] if ":" in line
                           for k, v in [line.split(":", 1)])
            assert "206" in lines[0], "Range unsupported"
            assert headers.get("content-range") == "bytes " + str(start) + "-" + str(end) + "/" + str(size)
            assert len(body) == end - start + 1, "Partial segment"
            path = Path(temp) / str(i)
            path.write_bytes(body)
            return {"index": i, "start": start, "end": end, "size": len(body),
                    "sha256": hashlib.sha256(body).hexdigest()}
        with ThreadPoolExecutor(max_workers=count) as pool:
            receipts = list(pool.map(part, ranges))
        archive = Path(temp) / "artifact.zip"
        h = hashlib.sha256()
        with archive.open("xb") as f:
            for i, _, _ in ranges:
                data = (Path(temp) / str(i)).read_bytes()
                h.update(data)
                f.write(data)
        actual = h.hexdigest()
        assert archive.stat().st_size == size and actual == expected, "Artifact digest mismatch"
        with zipfile.ZipFile(archive) as z:
            names = z.namelist()
            assert len(names) == 6 and len(set(names)) == 6
            assert len({name.lower() for name in names}) == 6
            for info in z.infolist():
                path = PurePosixPath(info.filename)
                assert path.name == info.filename and path.name not in {".", ".."}
                assert (info.external_attr >> 16) & 0o170000 != 0o120000
            directory.mkdir()
            z.extractall(directory)
        result = {"artifact_id": artifact_id, "size": size, "sha256": actual,
                  "segments": receipts, "files": sorted(names)}
        output.write_text(json.dumps(result, indent=2) + "\n")
        print(json.dumps({"verified": True, "artifact_id": artifact_id, "sha256": actual}))


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("artifact_id", type=int)
    parser.add_argument("size", type=int)
    parser.add_argument("sha256")
    parser.add_argument("directory", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    download(args.artifact_id, args.size, args.sha256, args.directory, args.output)
