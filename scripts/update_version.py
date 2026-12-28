import hashlib
import json
from datetime import datetime, timezone
from pathlib import Path

INC = 2

IGNORED = {".git", 
           "__pycache__", 
           ".DS_Store",
             "node_modules", 
             "bin", 
             ".env", 
             ".sh"}

def should_ignore(file_path: Path) -> bool:
    # check if IGNORED is within any part of the file path
    return any(part in file_path.as_posix() for part in IGNORED) 
 


def get_all_files(folder: str | Path) -> list[Path]:
    return [p for p in Path(folder).rglob("*") if p.is_file()]


def hash_file(file_path: Path) -> str:
    h = hashlib.sha256()
    h.update(file_path.as_posix().encode())
    h.update(b"\n")
    h.update(file_path.read_bytes())
    return h.hexdigest()


def hash_folder(folder: str | Path) -> str:
    files = sorted(f for f in get_all_files(folder) if not should_ignore(f))
    file_hashes = [hash_file(f) for f in files]
    return hashlib.sha256("\n".join(file_hashes).encode()).hexdigest()


new_hash = hash_folder("./")

# current time and date
# datetime object
time = datetime.now(timezone.utc)

major = time.strftime("%y")  # str(time.year)[:-2]
minor = time.month
patch = time.day

config = json.load(open("version.json"))

hash = config.get("hash", "")

if hash == new_hash:
    exit(0)  # No changes detected, exit early

build = config.get("build", 0)
# major, minor, patch = [int(x) for x in config["version"].split(".")]

build += INC

# if build % 10 == 0:
#     patch += INC

# if patch % 10 == 0:
#     minor += INC
#     patch = 0

# if minor > 9:
#     major += INC
#     minor = 0

config["version"] = f"{major}.{minor}.{patch}.{build}"
config["build"] = build
config["hash"] = new_hash
#config["updated"] = time.strftime("%b %d, %Y")

# utc string representation of the current time
utctime = time.isoformat()

config["updated"] = str(utctime)

with open("version.json", "w") as f:
    json.dump(config, f, indent=4)