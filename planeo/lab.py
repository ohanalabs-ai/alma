"""Provision private, disposable Alma Legion / Herdr pilot data. No production checkout."""
import argparse
import json
import os
from pathlib import Path
import secrets
import shutil
import subprocess

HERE = Path(__file__).resolve().parent
KIT = HERE / "kit"
ROLES = {
    "de": ("Distinguished Engineer", "rev", "codex", "Summarize the crew evidence and ask the operator."),
    "principal": ("Principal Engineer", "cmd", "claude", "Staff the ticket, join reports and escalate gaps."),
    "k8s": ("Kubernetes Engineer", "eng", "claude", "Review readiness and service boundaries."),
    "docker": ("Docker Engineer", "eng", "codex", "Check image identity and build evidence."),
    "github": ("GitHub Engineer", "eng", "codex", "Trace the revision and request independent review."),
}
CASES = [
    ("vote", "demo-website", "VOTE-18", ["docker-voting-app-example"], [
        ("Define release criteria", "de", "done", "Separate service health from release identity."),
        ("Check workload readiness", "k8s", "doing", "V1 reports a ready deployment. Check its revision."),
        ("Pin the voting image", "docker", "doing", "V2 reports vote:demo without a digest."),
        ("Trace build to commit", "github", "review", "Request an immutable commit and build attestation."),
        ("Review missing SBOM", "principal", "todo", "Ask the owner for a dated inventory."),
        ("Prepare release decision", "de", "todo", "Escalate unresolved evidence to the human reviewer."),
    ]),
    ("shop", "demo-presentation", "SHOP-42", ["demo-boutique-gitops", "gcp-microservices-demo"], [
        ("Map checkout dependencies", "de", "done", "S1 connects checkout and payment across two repositories."),
        ("Check service contract", "k8s", "doing", "Confirm compatibility at the payment boundary."),
        ("Verify payment image", "docker", "review", "S2 lacks provenance for payment:candidate."),
        ("Compare both revisions", "github", "doing", "Review the GitOps reference against the service change."),
        ("Request checkout tests", "principal", "todo", "Collect results for checkout and payment."),
        ("Prepare partner briefing", "de", "todo", "Report risks without declaring the rollout safe."),
    ]),
]
SLOTS = [f"{name}-{role}" for name,*_ in CASES for role in ROLES] + ["org-cto"]


def require(ok, why):
    if not ok:
        raise SystemExit(why)


def git(path, *args, env):
    return subprocess.check_output(["git", "-c", "core.hooksPath=/dev/null", "-C", str(path), *args],
                                   text=True, env=env).strip()


def save(path, obj):
    temp = path.with_name("." + path.name + "." + secrets.token_hex(5))
    with temp.open("x") as f:
        json.dump(obj, f, indent=2)
    temp.replace(path)


class Lab:
    def __init__(self, root):
        self.root = root
        self.home = root / "home"
        self.hc = shutil.which("hc")
        require(self.hc and Path(self.hc).is_absolute(), "Install Herdr Core (hc) on a trusted absolute PATH")
        self.env = dict(HOME=str(self.home), PATH=os.environ["PATH"], SHELL="/bin/bash",
                        TERM="xterm-256color", LANG="en_US.UTF-8", GIT_CONFIG_NOSYSTEM="1",
                        GIT_TERMINAL_PROMPT="0", HC_SESSION="planeo")
        self.marker = root / "pilot.json"

    def core(self, *args):
        return json.loads(subprocess.check_output([self.hc, *args, "--json"], env=self.env,
                                                  text=True, cwd=self.root, timeout=20))

    def project(self, name, ticket):
        path = self.root / "repos" / name
        path.mkdir(parents=True)
        def run(*args):
            return git(path, *args, env=self.env)
        run("init", "-q", "-b", "main")
        (path/"README.md").write_text(f"# {name}\n\n{ticket} · synthetic release rehearsal\n")
        (path/"AGENTS.md").write_text("Read only. Use only the local synthetic evidence. Ask before any change. Never push or deploy.\n")
        (path/"CLAUDE.md").write_text("@AGENTS.md\n")
        (path/"release.txt").write_text({
           "VOTE-18": "V1   deployment ready   3/3\nV2   vote:demo          digest missing\n",
           "SHOP-42": "S1   checkout -> payment\nS2   payment:candidate  tests missing\n",
           "ORG": "Two crews. Approved summaries only.\n"}[ticket])
        run("add", ".")
        run("-c", "user.name=Planeo Lab", "-c", "user.email=lab@example.invalid", "commit", "-qm", ticket+" release evidence")
        return path

    def init(self):
        # Keep the pilot's socket private and short on both macOS and Linux.
        # hc also binds a holder socket with an eight-character identifier.
        socket = self.root / "hc.sock"
        require(len(os.fsencode(socket.with_suffix(".holder.00000000.sock"))) <= 103,
                'Herdr needs a shorter socket path. Set PLANEO_HOME to a new short path such as "$HOME/.pa".')
        self.root.mkdir(mode=0o700, parents=True, exist_ok=False)
        conf = self.home / ".config/herdr-core"
        conf.mkdir(parents=True)
        (conf/"config.toml").write_text("notes = false\nsocket = " + json.dumps(str(socket),ensure_ascii=False) + "\n")
        (self.root/"sheepdog.toml").write_text('[herdr]\nbackend="hc"\n[web]\nshell=false\nfiles=false\n')
        (self.root/"empty.env").touch()
        tag = secrets.token_hex(12)
        data = dict(version=1, tag=tag, crews=[], seats={})
        for name, crew, ticket, names, tasks in CASES + [("org","planeo.dev","ORG",["planeo.dev"],[])]:
            repos = [self.project(n,ticket) for n in names]
            slots = []
            roles = ROLES if name != "org" else {"cto": ("Virtual CTO","cmd","codex","Approved crew summaries only.")}
            for role, (title, grade, harness, why) in roles.items():
                key = f"{name}-{role}"
                trees = []
                for repo in repos:
                    tree = self.root / "trees" / key / repo.name
                    git(repo, "worktree", "add", "-q", "-b", key, str(tree), "main", env=self.env)
                    trees.append(str(tree))
                path = Path(trees[0])
                unit = dict(id=key, callsign=title, agent=harness, role=grade, notes=[why],
                            skills=["planeo-staff" if role=="principal" else "planeo-request"], squads=[crew])
                slots.append(dict(unitId=key, area=role, why=why, unit=unit))
                data["seats"][key] = dict(name=key, crew=crew, title=title, harness=harness, trees=trees)
                rc = self.root / (key+".bashrc")
                rc.write_text("export PS1='"+key+" $ '\nexport HISTFILE=/dev/null\n"
                              "printf '%s\\n' '"+ticket+"   "+title+"   /   "+path.name+"'\n"
                              "git status -sb\ncat release.txt\n")
            if not tasks:
                break
            squad = dict(id=crew, name=crew, cwd=str(repos[0]), formation="pincer", slots=slots,
                         orders=dict(timeLimit=30,worktrees=True,noPushMain=True,onFail="halt"), signoff=True)
            board = dict(id=ticket,name=ticket,workspace=crew,workspaceFolder=squad["cwd"],cwd=squad["cwd"],parallel=3)
            cards = []
            for i,(title,role,col,body) in enumerate(tasks):
                owner = name+"-"+role
                seat = data["seats"][owner]
                cards.append(dict(id=ticket+"."+str(i+1), boardId=ticket, title=title,body=body,column=col,
                                  workspace=crew,workspaceFolder=squad["cwd"],cwd=seat["trees"][0],
                                  chat=dict(paneId=owner,workspace=crew,agent=seat["harness"]),agent=seat["harness"]))
            data["crews"].append(dict(squad=squad,board=board,cards=cards,repos=names,prefix=name))
        save(self.marker,data)

    def read(self):
        require(self.root.is_dir() and self.root.stat().st_uid == os.getuid() and not self.root.stat().st_mode & 0o077
                and not self.marker.is_symlink(), "Choose a private owned pilot root.")
        data = json.loads(self.marker.read_text())
        require(data["version"]==1 and set(data["seats"])==set(SLOTS), "Unexpected roster")
        return data

    def verify(self, resume=False):
        data = self.read()
        live = {x["name"]:x for x in self.core("ls")["terminals"] if x.get("name")}
        for key, seat in data["seats"].items():
            for folder in seat["trees"]:
                path = Path(folder)
                require(path.resolve().parent==self.root/"trees"/key and
                        git(path,"branch","--show-current",env=self.env)==key,"Wrong worktree "+key)
            if key not in live and resume:
                args = ["run","--json","--bg","--keep","--no-parent","--name",key,"--cwd",seat["trees"][0],
                        "--label","planeo="+data["tag"],"--label","crew="+seat["crew"],"--",
                        "/bin/bash","--noprofile","--rcfile",str(self.root/(key+".bashrc")),"-i"]
                subprocess.run([self.hc,*args],env=self.env,check=True,stdout=subprocess.DEVNULL,timeout=15)
            info=self.core("get",key)
            require(info["name"]==key and info["labels"].get("planeo")==data["tag"] and
                    info["labels"].get("crew")==seat["crew"] and info["cwd"]==seat["trees"][0]
                    and info["state"]=="live", "Unrecognized terminal "+key)
            seat["address"]=info["address"]
            print(seat["crew"],key,info["address"],Path(info["cwd"]).name,flush=True)
        if resume:
            save(self.marker,data)
        return data

    def stop(self):
        data = self.read()
        for item in self.core("ls")["terminals"]:
            if (item.get("name") or "").removesuffix("-agent") not in SLOTS:
                continue
            info = self.core("get",item["address"])
            if info["labels"].get("planeo")==data["tag"]:
                subprocess.run([self.hc,"kill",item["address"]],env=self.env,check=True,stdout=subprocess.DEVNULL)


def main():
    os.umask(0o077)
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--root",type=Path,default=Path.home()/".planeo-alma")
    s=p.add_subparsers(dest="action",required=True)
    for name in ("init","check","resume","stop","voice","demo","voice-setup","voice-live"):
        s.add_parser(name)
    for name in ("attach","agent"):
        sub=s.add_parser(name)
        sub.add_argument("seat",choices=SLOTS)
        sub.add_argument("--channel",choices=["agent","shell"],default="shell")
        if name=="agent":
            sub.add_argument("--no-daemon",action="store_true")
            sub.add_argument("--tools",action="store_true")
            sub.add_argument("--harness",choices=["claude","codex","agy","gemini","pi"])
    a=p.parse_args()
    lab=Lab(a.root.expanduser().resolve())
    if a.action=="init":
        lab.init()
    if a.action=="stop":
        lab.stop()
        return
    data=lab.verify(a.action in ("init","resume"))
    if a.action in ("voice","demo","voice-setup","voice-live"):
        dog=shutil.which("sheepdog")
        require(dog,"Install Sheepdog before using this option")
        flags=["demo","--no-open","--port","7778"] if a.action=="demo" else [
              "serve","--voice","off","--brain","off","--cli","off","--port","7777"]
        secrets_file=lab.root/"empty.env"
        if a.action.startswith("voice-"):
            secrets_file=lab.root/"voice.env"
            flags=["init"] if a.action=="voice-setup" else ["serve","--voice","openai","--brain","off","--cli","off","--port","7777"]
        os.chdir(lab.root)
        os.execve(dog,[dog,*flags,"--config",str(lab.root/"sheepdog.toml"),
                       "--env-file",str(secrets_file)],lab.env)
    if a.action=="attach":
        os.execve(lab.hc,[lab.hc,"attach",a.seat+("-agent" if a.channel=="agent" else "")],lab.env)
    if a.action=="agent":
        seat=data["seats"][a.seat]

        cli=a.harness or seat["harness"]
        exe=shutil.which(cli)
        require(exe and Path(exe).is_absolute(),"Install "+cli+" on a trusted PATH")
        opts=["--sandbox","read-only","--no-alt-screen"] if cli=="codex" else []
        if cli=="codex" and a.no_daemon:
            opts.append("--no-daemon")
        env = lab.env.copy()
        if a.tools:
            require(a.seat!="org-cto" and cli in ("codex","claude"),"Tools require a Claude or Codex crew seat")
            settings=lab.root/"tools"/seat["crew"]
            require((settings/"mcp.json").is_file() and (settings/"config.toml").is_file(), "Run planeo/tools.py first")
            if cli=="claude":
                opts.extend(["--strict-mcp-config","--mcp-config",str(settings/"mcp.json")])
            else:
                # Override only these MCP entries. All seats still use one disposable pilot home.
                import tomllib
                for name,entry in tomllib.loads((settings/"config.toml").read_text())["mcp_servers"].items():
                    for key in ["command","args"]:
                        opts.extend(["-c","mcp_servers."+name+"."+key+"="+json.dumps(entry[key])])
        subprocess.run([lab.hc,"run","--bg","--name",a.seat+"-agent","--parent",a.seat,"--no-notify",
                        "--cwd",seat["trees"][0],"--label","planeo="+data["tag"],"--label","crew="+seat["crew"],
                        "--",exe,*opts],env=env,check=True)
        print("Use the Agent tab or attach the agent to complete interactive setup in the pilot home.")


if __name__=="__main__":
    main()
