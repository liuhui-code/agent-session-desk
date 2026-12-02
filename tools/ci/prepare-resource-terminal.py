"""Prepare a fresh, pinned measurement host; never read daily Terminal settings."""
import argparse
import sys
import urllib.request
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "release"))
from package_windows import extract_terminal
from terminal_profile import write_settings

URL = ("https://github.com/microsoft/terminal/releases/download/v1.25.3131.0/"
       "Microsoft.WindowsTerminal_1.25.3131.0_x64.zip")

if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("destination", type=Path)
    args = p.parse_args()
    args.destination.mkdir(parents=True, exist_ok=False)
    archive = args.destination / "terminal.zip"
    urllib.request.urlretrieve(URL, archive)
    host = args.destination / "host"
    extract_terminal(archive, host)
    write_settings(host)
    print((host / "WindowsTerminal.exe").resolve())
