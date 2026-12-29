"""Build one local MCP profile per crew. No change to default global profiles."""
import argparse
import json
import os
from pathlib import Path
import sys
from lab import CASES, KIT, Lab, require, save


def profiles(root, python):
    require(python.is_absolute() and os.access(python, os.X_OK), "Expected an absolute Python executable")
    for _,crew,*_ in CASES:
        settings = root / "tools" / crew
        settings.mkdir(mode=0o700, parents=True, exist_ok=True)
        commands = {tool: ["-I", str(KIT/"planeo/platform/fixture_mcp.py"),crew,tool]
                    for tool in ("search","github","kubernetes")}
        commands["principal"] = ["-B","-E","-s",str(KIT/"planeo/methods/remote.py"),
                                 "--crew",crew,"--transport","stub","--friday",str(KIT/"friday-input"),
                                 "--state",str(settings/"state"),"--trust-dir",str(settings/"pins"),
                                 "--sign","combined" if os.getenv("PLANEO_PY") else "off"]
        servers = {key:dict(command=str(python),args=args) for key,args in commands.items()}
        save(settings/"mcp.json", {"mcpServers":servers})
        lines = []
        for key,entry in servers.items():
            lines.extend([f"[mcp_servers.{key}]", "command = "+json.dumps(entry["command"]),
                          "args = "+json.dumps(entry["args"]),""])
        (settings/"config.toml").write_text("\n".join(lines))
        print(crew,"3 read-only tools and 1 review fixture")


if __name__=="__main__":
    os.umask(0o077)
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--root",type=Path,default=Path.home()/".planeo-alma")
    lab=Lab(p.parse_args().root.resolve())
    lab.read()
    profiles(lab.root,Path(os.getenv("PLANEO_PY",sys.executable)))
