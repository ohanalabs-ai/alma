"""Offline reviewed observation projection. Inputs are inert data, never Cypher source."""
import argparse
import hashlib
import json
import os
from pathlib import Path
from lab import Lab, require

QUERY = """UNWIND $events AS e
MERGE (c:PlaneoCrew {org:e.org, name:e.crew})
MERGE (t:PlaneoTicket {org:e.org, crew:e.crew, ticket:e.ticket})
MERGE (o:PlaneoObservation {org:e.org, crew:e.crew, id:e.id})
SET o.text=e.text, o.source=e.source, o.owner=e.owner
MERGE (c)-[:OWNS]->(t)
MERGE (t)-[:SUPPORTED_BY]->(o)
"""

def project(data, review):
    events = []
    for crew in data["crews"]:
        name = crew["squad"]["id"]
        ticket = crew["board"]["id"]
        for note in review["Notes"].get(ticket, []):
            require(data["seats"][note["Owner"]]["crew"] == name, "Invalid observation owner")
            if note["Reviewed"] is not True:
                continue
            event = dict(org="planeo.dev", crew=name, ticket=ticket,
                         owner=note["Owner"], text=note["Text"], source=note["Source"])
            event["id"] = hashlib.sha256(json.dumps(event, sort_keys=True).encode()).hexdigest()
            events.append(event)
    return events


if __name__=="__main__":
    os.umask(0o077)
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--root", type=Path, default=Path.home()/".planeo-alma")
    p.add_argument("--out", type=Path, required=True)
    a=p.parse_args()
    lab=Lab(a.root.resolve())
    data=lab.read()
    events=project(data,json.loads((lab.root/"review.json").read_text()))
    a.out.mkdir(mode=0o700)
    (a.out/"params.json").write_text(json.dumps({"events": events},indent=2))
    (a.out/"import.cypher").write_text(QUERY)
    lines=["# Reviewed observations",""]
    for event in events:
        key=event["id"]
        lines.append(f"- [{event['ticket']} · {event['owner']}]({key}.md)")
        body="\n".join("    "+line for line in event["text"].splitlines())
        (a.out/(key+".md")).write_text(f"---\ntype: observation\ncrew: {event['crew']}\nticket: {event['ticket']}\n---\n\n# {event['owner']}\n\n{body}\n")
    (a.out/"index.md").write_text("\n".join(lines)+"\n")
    print(len(events),"reviewed observations exported. No remote write.")
