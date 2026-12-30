#!/usr/bin/env bash
# Fresh exact public source lock + nested installed TestFile + independent peer.
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."; root="$PWD"; compiler="${WANG_GATE_COMPILER:-wang}"; pin="${1:-}"
[[ "$pin" =~ ^[0-9a-f]{40}$ ]] || { echo 'usage: RunInstalledStreamPeer.sh <reviewed exact public grpc source>' >&2; exit 2; }
scratch=$(mktemp -d /tmp/wang-grpc-installed.XXXXXX); trap 'rm -rf -- "$scratch"' EXIT HUP INT TERM
mkdir -p "$scratch/app/tests/nested"; cd "$scratch/app"; export WANG_HOME="$scratch/home"
git -C "$root" show "$pin:integration/ServerStreamPeer.wang" | sed 's@import "../src/Lib.wang" as Grpc;@import Grpc;@' > Main.wang
cat > tests/nested/Installed.test.wang <<'WANG'
import Grpc;
@Test
fn InstalledExactStreamApi(){
    AssertEq(grpc.EncodeFrame("00ff",false),"000000000200ff");
    const closed=grpc.NewH2cClientBounded("invalid",100);Assert(!closed.Connected);
    const result=grpc.H2cServerStreamCollect(closed,"/fixture.Game/Subscribe","invalid","00ff",3,4,64);
    Assert(!result.Ok&&!result.UnknownOutcome);AssertEq(result.Messages.Len(),0);AssertEq(result.Error,"not_connected");
    grpc.H2cClose(closed);
}
WANG
cat > wang.toml <<'MANIFEST'
[package]
name = "grpc-installed-stream"
version = "0.1.0"
entry = "Main.wang"
[dependencies]
Grpc = { git = "https://github.com/neko233-com/wang-grpc", branch = "main" }
ByteCodec = { git = "https://github.com/neko233-com/wang-bytes", branch = "main" }
MANIFEST
"$compiler" get . --install Grpc --commit "$pin" --install ByteCodec --commit e5fda831df8bcdfb8f518cdf58fb2223ad042fce --reachable
python3 -B -c 'import sys,tomllib; d=tomllib.load(open("wang.lock","rb")); rows={r["name"]:r for r in d["packages"]};assert d["version"]==3 and set(rows)=={"Grpc","ByteCodec"} and rows["Grpc"]["commit"]==sys.argv[1] and rows["ByteCodec"]["commit"]=="e5fda831df8bcdfb8f518cdf58fb2223ad042fce";print("exact cold grpc+bytes v3 lock")' "$pin"
before=$(shasum -a256 wang.lock|cut -d' ' -f1); export GIT_ALLOW_PROTOCOL=none
"$compiler" check . --ownership
"$compiler" test tests/nested --list --json
"$compiler" test tests/nested --strict -j 1
"$compiler" test tests/nested/Installed.test.wang --strict --native -j 1
"$compiler" build-bin . --no-plugins -o "$scratch/native"
python3 -B - "$root" "$compiler" "$scratch" <<'PY'
import importlib.util,pathlib,sys
root,compiler,scratch=sys.argv[1:];spec=importlib.util.spec_from_file_location('peer',pathlib.Path(root)/'integration/RunServerStreamPeer.py');peer=importlib.util.module_from_spec(spec);spec.loader.exec_module(peer)
peer.ROOT=pathlib.Path(scratch)/'app'
for label,base in [('VM',[compiler,'run','.','--']),('native',[str(pathlib.Path(scratch)/'native/grpc-installed-stream')])]:
 for mode in list(peer.CASES)[:3]:peer.run_case(base,mode);print(label,mode,'PASS')
PY
after=$(shasum -a256 wang.lock|cut -d' ' -f1); [[ "$before" == "$after" ]]; echo "OFFLINE_LOCK_SHA256 $after"
