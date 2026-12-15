"""Read-only release asset checks; never executes Windows payloads."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import hashlib
import json
from pathlib import Path, PurePosixPath
import urllib.request
import zipfile

REPO = "liuhui-code/agent-session-desk"
SOURCE_HASH = "ceaa015120589ada70b08177c13fad15e574589ba0588fa93c2b9b8feb8d631d"


def digest(path):
    h = hashlib.sha256()
    with Path(path).open("rb") as f:
        for block in iter(lambda: f.read(1024 * 1024), b""):
            h.update(block)
    return h.hexdigest()


def verify(root, revision, tag):
    root = Path(root)
    names = {"SHA256SUMS", "manifest.json", "asd-update.json", "psmux-source.zip",
             "asd-windows-amd64.exe", "asd-windows-x64-" + tag.removeprefix("v") + ".zip"}
    actual = {p.name for p in root.iterdir() if p.is_file()}
    assert actual == names, ("unexpected asset set", actual)
    expected = {}
    for line in (root / "SHA256SUMS").read_text().splitlines():
        sha, name = line.split("  ", 1)
        assert name in names and name != "SHA256SUMS" and name not in expected
        expected[name] = sha
    assert set(expected) == names - {"SHA256SUMS"}
    assets = {}
    for name in sorted(names):
        sha = digest(root / name)
        assert name == "SHA256SUMS" or sha == expected[name], name
        assets[name] = {"size": (root / name).stat().st_size, "sha256": sha}
    assert assets["psmux-source.zip"]["sha256"] == SOURCE_HASH
    contract = json.loads((root / "asd-update.json").read_text(encoding="utf-8-sig"))
    manifest = json.loads((root / "manifest.json").read_text(encoding="utf-8-sig"))
    assert contract["revision"] == revision and contract["tag"] == tag
    assert contract["sha256"] == assets["asd-windows-amd64.exe"]["sha256"]
    assert contract["size"] == assets["asd-windows-amd64.exe"]["size"]
    assert manifest["product_source_commit"] == revision and manifest["version"] == tag
    archive = root / ("asd-windows-x64-" + tag.removeprefix("v") + ".zip")
    with zipfile.ZipFile(archive) as z:
        members = z.namelist()
        assert len(members) == len(set(members)) == len({s.lower() for s in members})
        assert set(members) == set(manifest["files"]) | {"manifest.json"}
        for name in members:
            path = PurePosixPath(name)
            assert not path.is_absolute() and ".." not in path.parts and "\\" not in name and ":" not in name
            assert (z.getinfo(name).external_attr >> 16) & 0o170000 != 0o120000
            if name == "manifest.json":
                assert z.read(name) == (root / name).read_bytes()
            else:
                h = hashlib.sha256()
                with z.open(name) as f:
                    for block in iter(lambda: f.read(1024 * 1024), b""):
                        h.update(block)
                assert h.hexdigest() == manifest["files"][name], name
        assert manifest["files"]["asd.exe"] == assets["asd-windows-amd64.exe"]["sha256"]
        assert manifest["files"]["asd-update.json"] == assets["asd-update.json"]["sha256"]
        for name, sha in contract["compatibility"]["runtime"].items():
            assert manifest["files"]["terminal-runtime/" + name] == sha
        readme = z.read("README.md").decode("utf-8")
        assert "Alpha 8" in readme and "取消 512 KiB" in readme
        assert "question" in readme and "真实 CLI 联调尚未验证" in readme
        assert "LICENSE" in z.read("THIRD_PARTY_NOTICES.md").decode("utf-8")
        assert b"vcs.revision" in z.read("build-info.txt")
        assert revision.encode() in z.read("build-info.txt")
        assert revision.encode() in z.read("launcher-build-info.txt")
    return {"revision": revision, "tag": tag, "assets": assets,
            "payload_files": len(manifest["files"]), "zip_files": len(members),
            "compatibility": contract["compatibility"]}


def read_json(url):
    req = urllib.request.Request(url, headers={"Accept": "application/vnd.github+json", "User-Agent": "asd-public-release-verification"})
    with urllib.request.urlopen(req, timeout=60) as r:
        return json.load(r)


def public_download(root, revision, tag, release_id):
    data = read_json("https://api.github.com/repos/" + REPO + "/releases/tags/" + tag)
    assert not data["draft"] and data["prerelease"] and data["id"] == release_id
    assert data["tag_name"] == tag and len(data["assets"]) == 6
    ref = read_json("https://api.github.com/repos/" + REPO + "/git/ref/tags/" + tag)
    obj = ref["object"]
    assert obj["type"] == "tag", "annotated tag required"
    annotated = read_json(obj["url"])
    assert annotated["object"]["sha"] == revision
    root.mkdir()
    def download(asset):
        name = asset["name"]
        assert PurePosixPath(name).name == name and name not in {".", ".."}
        size = asset["size"]
        if size > 4 * 1024 * 1024:
            count = 16 if size > 16 * 1024 * 1024 else 8
            width = (size + count - 1) // count
            ranges = [(start, min(size, start + width) - 1) for start in range(0, size, width)]
            def chunk(bounds):
                start, end = bounds
                req = urllib.request.Request(asset["browser_download_url"], headers={
                    "User-Agent": "asd-public-release-verification",
                    "Range": "bytes=" + str(start) + "-" + str(end)})
                for attempt in range(3):
                    with urllib.request.urlopen(req, timeout=90) as response:
                        assert response.status == 206
                        assert response.headers.get("Content-Range") == "bytes " + str(start) + "-" + str(end) + "/" + str(size)
                        body = response.read(end - start + 2)
                        if len(body) == end - start + 1:
                            return body
                    assert attempt < 2, "Partial anonymous segment after bounded retries"
            with ThreadPoolExecutor(max_workers=count) as parts:
                blocks = list(parts.map(chunk, ranges))
            with (root / name).open("xb") as f:
                for block in blocks:
                    f.write(block)
        else:
            req = urllib.request.Request(asset["browser_download_url"], headers={"User-Agent": "asd-public-release-verification"})
            with urllib.request.urlopen(req, timeout=90) as r, (root / name).open("xb") as f:
                while block := r.read(1024 * 1024):
                    f.write(block)
        assert (root / name).stat().st_size == asset["size"]
        assert asset["digest"] == "sha256:" + digest(root / name)
    with ThreadPoolExecutor(max_workers=4) as pool:
        list(pool.map(download, data["assets"]))
    result = verify(root, revision, tag)
    result.update(release_id=data["id"], url=data["html_url"], published_at=data["published_at"],
                  tag_object=obj["sha"], anonymous=True, notes=data["body"])
    return result


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("mode", choices=["local", "public"])
    parser.add_argument("directory", type=Path)
    parser.add_argument("revision")
    parser.add_argument("tag")
    parser.add_argument("output", type=Path)
    parser.add_argument("--release-id", type=int)
    args = parser.parse_args()
    if args.mode == "local":
        result = verify(args.directory, args.revision, args.tag)
    else:
        result = public_download(args.directory, args.revision, args.tag, args.release_id)
    args.output.write_text(json.dumps(result, ensure_ascii=False, indent=2) + "\n")
    print(json.dumps({"verified": True, "files": len(result["assets"]), "tag": args.tag}))
