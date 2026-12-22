"""Package committed corresponding source plus pinned Go dependency sources."""
import argparse
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import zipfile

root=Path(__file__).resolve().parent.parent
parser=argparse.ArgumentParser(description=__doc__)
parser.add_argument('--version',required=True)
parser.add_argument('--output',type=Path,required=True)
args=parser.parse_args()
commit = subprocess.check_output(
    ["git", "rev-parse", "--verify", "HEAD^{commit}"], cwd=root, text=True
).strip()
subprocess.run(["git", "diff", "--exit-code", commit, "--"], cwd=root, check=True, stdout=subprocess.DEVNULL)
git_dir = subprocess.check_output(["git", "rev-parse", "--absolute-git-dir"], cwd=root, text=True).strip()
args.output.mkdir(parents=True,exist_ok=True)
with tempfile.TemporaryDirectory(prefix='usb-relay-source-') as temporary:
    temporary=Path(temporary)
    archive=temporary/'committed.zip'
    subprocess.run(['git','archive','--format=zip','--output',str(archive),commit],cwd=root,check=True)
    stage=temporary/'source';stage.mkdir()
    with zipfile.ZipFile(archive) as source:
        for entry in source.infolist():
            path=(stage/entry.filename).resolve()
            if not path.is_relative_to(stage.resolve()):raise RuntimeError('Unsafe source path')
        source.extractall(stage)
    tree = subprocess.check_output(["git", "ls-tree", "-r", "-z", "--name-only", commit], cwd=root)
    archived = {path.relative_to(stage).as_posix() for path in stage.rglob("*") if path.is_file()}
    # An export-ignore attribute would silently drop files from the corresponding source.
    if archived != set(tree.decode("utf-8").rstrip("\0").split("\0")):
        raise SystemExit("The source archive does not contain exactly the committed files")
    # Check the extracted files: a local copy in the checkout could hide one that is not committed.
    subprocess.run(
        [sys.executable, str(stage / "scripts" / "check-publication.py"), "--commit", commit],
        cwd=stage,
        env={**os.environ, "GIT_DIR": git_dir, "PYTHONDONTWRITEBYTECODE": "1"},
        check=True,
        stdout=sys.stderr,
    )
    subprocess.run(['go','mod','vendor'],cwd=stage,env={**os.environ,'GOWORK':'off'},check=True)
    output=args.output/('USB-Relay-'+args.version+'-source.zip')
    with zipfile.ZipFile(output,'w',zipfile.ZIP_DEFLATED,compresslevel=6) as result:
        for path in sorted(stage.rglob('*')):
            if path.is_file():result.write(path,path.relative_to(stage))
    print(output.name)
