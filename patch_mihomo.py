#!/usr/bin/env python3
import shutil
import sys
from pathlib import Path

mihomo_dir = Path(sys.argv[1]).resolve()
repo_dir = Path(__file__).resolve().parent

# 1. Copy overlay files (decoy package + mili_dialmode.go)
shutil.copytree(repo_dir / "overlay", mihomo_dir, dirs_exist_ok=True)

# 2. Patch adapter/outbound/base.go
base_go = mihomo_dir / "adapter/outbound/base.go"
s = base_go.read_text()
old_basic = '\tDialerProxy string      `proxy:"dialer-proxy,omitempty"` // don\'t apply this option into groups, but can set a group name in a proxy'
new_basic = old_basic + '\n\tDialMode    string      `proxy:"dial-mode,omitempty"`'
assert old_basic in s, "BasicOption.DialerProxy not found"
s = s.replace(old_basic, new_basic, 1)

old_newdialer = (
    "func (b *BasicOption) NewDialer(opts []dialer.Option) C.Dialer {\n"
    "\tcDialer := b.DialerForAPI"
)
new_newdialer = (
    "func (b *BasicOption) NewDialer(opts []dialer.Option) C.Dialer {\n"
    '\tif b.DialMode != "" {\n'
    "\t\topts = append(opts, dialer.WithDialMode(b.DialMode))\n"
    "\t}\n"
    "\tcDialer := b.DialerForAPI"
)
assert old_newdialer in s, "BasicOption.NewDialer not found"
s = s.replace(old_newdialer, new_newdialer, 1)
base_go.write_text(s)

# 3. Patch component/dialer/options.go
opts_go = mihomo_dir / "component/dialer/options.go"
s = opts_go.read_text()
old_opt = "\tmpTcp         bool\n\tresolver      resolver.Resolver"
new_opt = "\tmpTcp         bool\n\tdialMode      string\n\tresolver      resolver.Resolver"
assert old_opt in s, "option.mpTcp not found"
s = s.replace(old_opt, new_opt, 1)
opts_go.write_text(s)

# 4. Patch component/dialer/dialer.go
dialer_go = mihomo_dir / "component/dialer/dialer.go"
s = dialer_go.read_text()
old_switch = """\ttcpConcurrent := GetTcpConcurrent()

\tswitch network {
\tcase "tcp4", "tcp6", "udp4", "udp6":
\t\tif tcpConcurrent {
\t\t\treturn parallelDialContext(ctx, network, ips, port, opt)
\t\t}
\t\treturn serialDialContext(ctx, network, ips, port, opt)
\tcase "tcp", "udp":
\t\tif tcpConcurrent {
\t\t\tif opt.prefer != 4 && opt.prefer != 6 {
\t\t\t\treturn parallelDialContext(ctx, network, ips, port, opt)
\t\t\t}
\t\t\treturn dualStackDialContext(ctx, parallelDialContext, network, ips, port, opt)
\t\t}
\t\treturn dualStackDialContext(ctx, serialDialContext, network, ips, port, opt)
\tdefault:
\t\treturn nil, ErrorInvalidedNetworkStack
\t}"""

new_switch = """\tif opt.dialMode != "" {
\t\topt.tfo = false
\t\topt.mpTcp = false
\t}

\ttcpConcurrent := GetTcpConcurrent()

\tvar conn net.Conn
\tswitch network {
\tcase "tcp4", "tcp6", "udp4", "udp6":
\t\tif tcpConcurrent {
\t\t\tconn, err = parallelDialContext(ctx, network, ips, port, opt)
\t\t} else {
\t\t\tconn, err = serialDialContext(ctx, network, ips, port, opt)
\t\t}
\tcase "tcp", "udp":
\t\tif tcpConcurrent {
\t\t\tif opt.prefer != 4 && opt.prefer != 6 {
\t\t\t\tconn, err = parallelDialContext(ctx, network, ips, port, opt)
\t\t\t} else {
\t\t\t\tconn, err = dualStackDialContext(ctx, parallelDialContext, network, ips, port, opt)
\t\t\t}
\t\t} else {
\t\t\tconn, err = dualStackDialContext(ctx, serialDialContext, network, ips, port, opt)
\t\t}
\tdefault:
\t\treturn nil, ErrorInvalidedNetworkStack
\t}
\tif err != nil {
\t\treturn nil, err
\t}
\tif opt.dialMode != "" && strings.HasPrefix(network, "tcp") {
\t\treturn wrapMiLiDialMode(ctx, conn, opt)
\t}
\treturn conn, nil"""

assert old_switch in s, "DialContext switch not found"
s = s.replace(old_switch, new_switch, 1)
dialer_go.write_text(s)


# 5. Ensure mihomo/go.mod enables Go 1.24+ language features (min/max/range-over-int used by decoy)
go_mod = mihomo_dir / "go.mod"
gm = go_mod.read_text()
import re
gm = re.sub(r'^go\s+1\.2[0-3](\.\d+)?$', 'go 1.24', gm, count=1, flags=re.MULTILINE)
go_mod.write_text(gm)

print("Successfully patched mihomo with MiLi-Core zero-copy dial-mode!")
