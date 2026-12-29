#!/usr/bin/env python3
"""Independent prior-knowledge HTTP/2 TCP peer, no external gRPC deployment."""
import os
from pathlib import Path
import socket
import struct
import subprocess
import tempfile
import time

ROOT=Path(__file__).resolve().parents[1]
PREFACE=b"PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"
CASES={"fragmented":"ok","empty":"ok","error":"grpc_error","trailers_only":"grpc_error",
       "missing_media":"missing_content_type","bad_media":"invalid_content_type","pseudo_order":"invalid_http_status",
       "late_status":"invalid_status_trailer","duplicate_status":"invalid_status_trailer","missing_status":"missing_grpc_status",
       "truncated":"invalid_stream_message_length","compression":"unsupported_compression","message_count":"message_count_limit",
       "message_size":"message_size_limit","response_limit":"response_limit","wrong_stream":"invalid_data_frame","timeout":"timeout"}

def take(sock,n):
    data=bytearray()
    while len(data)<n:
        part=sock.recv(n-len(data))
        if not part: raise AssertionError("truncated incoming frame")
        data.extend(part)
    return bytes(data)

def frame(typ,flags,sid,data=b""):
    return len(data).to_bytes(3,"big")+bytes([typ,flags])+struct.pack("!I",sid)+data

def read_frame(sock):
    h=take(sock,9); n=int.from_bytes(h[:3],"big")
    assert n<=16384
    return h[3],h[4],struct.unpack("!I",h[5:])[0]&0x7fffffff,take(sock,n)

def literal(name,value):
    a=name.encode("ascii"); b=value.encode("ascii"); assert len(a)<128 and len(b)<128
    return b"\x00"+bytes([len(a)])+a+bytes([len(b)])+b

def initial(media="application/grpc+proto"):
    return b"\x88"+(literal("content-type",media) if media else b"")

def trailers(status=0,message=None):
    return literal("grpc-status",str(status))+(literal("grpc-message",message) if message else b"")

def envelope(data,compressed=0):
    return bytes([compressed])+struct.pack("!I",len(data))+data

def response(mode):
    start=frame(1,4,1,initial()); end=frame(1,5,1,trailers())
    if mode=="missing_media": return frame(1,4,1,initial(""))
    if mode=="bad_media": return frame(1,4,1,initial("text/plain"))
    if mode=="pseudo_order": return frame(1,4,1,literal("content-type","application/grpc")+b"\x88")
    if mode=="late_status": return frame(1,4,1,initial()+trailers())
    if mode=="duplicate_status": return start+frame(1,5,1,trailers()+trailers())
    if mode=="missing_status": return start+frame(0,1,1,envelope(b"a"))
    if mode=="trailers_only": return frame(1,5,1,initial()+trailers(7,"failure"))
    if mode=="error": return start+frame(0,0,1,envelope(b"a"))+frame(1,5,1,trailers(7,"failure"))
    if mode=="empty": return start+end
    if mode=="truncated": return start+frame(0,0,1,b"\x00\x00\x00\x00\x03x")+end
    if mode=="compression": return start+frame(0,0,1,envelope(b"a",1))+end
    if mode=="message_count": return start+frame(0,0,1,envelope(b"")*4)+end
    if mode=="message_size": return start+frame(0,0,1,envelope(b"12345"))+end
    if mode=="response_limit": return start+frame(0,0,1,b"x"*65)
    if mode=="wrong_stream": return start+frame(0,0,3,envelope(b"a"))
    if mode=="timeout": return start+frame(0,0,1,b"\x00")
    assert mode=="fragmented"
    wire=envelope(b"\x00\xff")+envelope("茶".encode())+envelope(b"")
    return start+b"".join(frame(0,0,1,part) for part in (wire[:2],wire[2:6],wire[6:11],wire[11:]))+end

def peer(sock,mode):
    assert take(sock,24)==PREFACE
    t,f,s,d=read_frame(sock); assert (t,f,s)==(4,0,0)
    sock.sendall(frame(4,0,0))
    saw_headers=False; saw_data=False
    for _ in range(8):
        t,f,s,d=read_frame(sock)
        if t==4: assert (f,s,d)==(1,0,b"")
        elif t==1:
            assert not saw_headers and (f,s)==(4,1) and b"/fixture.Game/Subscribe" in d
            saw_headers=True
        elif t==0:
            assert saw_headers and not saw_data and (f,s)==(1,1) and d==envelope(b"\x00\xff")
            saw_data=True; break
        else: raise AssertionError((t,f,s,d))
    assert saw_headers and saw_data
    raw=response(mode)
    sock.sendall(raw[:7]); sock.sendall(raw[7:])
    if mode=="timeout": time.sleep(.25)
    # Only WINDOW_UPDATE/control frames may follow: no second request/replay.
    remainder=bytearray()
    while True:
        try: data=sock.recv(4096)
        except ConnectionResetError: break
        if not data: break
        remainder.extend(data); assert len(remainder)<65536
    offset=0
    while offset+9<=len(remainder):
        n=int.from_bytes(remainder[offset:offset+3],"big")
        assert remainder[offset+3] not in (0,1), "request replay"
        assert remainder[offset+3] in (4,6,8),remainder.hex()
        offset+=9+n
    assert offset==len(remainder), "partial outbound control frame"


def run_case(base,mode):
    with socket.socket() as listener:
        listener.bind(("127.0.0.1",0)); listener.listen(1); listener.settimeout(5)
        endpoint=f"127.0.0.1:{listener.getsockname()[1]}"
        proc=subprocess.Popen(base+[mode,endpoint,CASES[mode]],cwd=ROOT,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
        try:
            conn,_=listener.accept()
            with conn:
                conn.settimeout(5); peer(conn,mode)
            out,err=proc.communicate(timeout=5)
            assert proc.returncode==0 and ("PASS "+mode).encode() in out,(mode,out,err)
        finally:
            if proc.poll() is None:
                proc.terminate()
                try: proc.communicate(timeout=2)
                except subprocess.TimeoutExpired: proc.kill();proc.communicate(timeout=2)

if __name__=="__main__":
    compiler=os.environ.get("WANG_GATE_COMPILER","wang")
    modes=os.environ.get("WANG_GATE_MODE",",".join(CASES)).split(",")
    assert all(mode in CASES for mode in modes)
    with tempfile.TemporaryDirectory(prefix="grpc-stream-peer-") as tmp:
        out=Path(tmp)/"native"
        subprocess.run([compiler,"check","--ownership","integration/ServerStreamPeer.wang"],cwd=ROOT,check=True,timeout=30)
        subprocess.run([compiler,"build-bin","integration/ServerStreamPeer.wang","--no-plugins","-o",str(out)],cwd=ROOT,check=True,timeout=90)
        for label,base in (("VM",[compiler,"run","integration/ServerStreamPeer.wang","--"]),("native",[str(out/"wang-grpc")])):
            for mode in modes:
                run_case(base,mode); print(label,mode,"PASS")
