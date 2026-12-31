"""Render the served CRD schemas without contacting a cluster."""
from html import escape
import json
from pathlib import Path

import yaml


def cell(value):
    return " ".join(value.split()).replace("|", r"\|")


def literal(value):
    # HTML entities keep pipes inside table cells on both GitHub and MkDocs.
    text = escape(str(value))
    for char in "|[]*_\\":
        text = text.replace(char, f"&#{ord(char)};")
    return f"<code>{text}</code>"


def constraints(schema):
    if "default" in schema:
        yield "Default `" + json.dumps(schema["default"]) + "`"
    if "enum" in schema:
        yield "One of " + ", ".join(f"`{v}`" for v in schema["enum"])
    for field, label in (("format", "Format"), ("minItems", "Min items"),
                         ("maxItems", "Max items"), ("minimum", "Minimum"),
                         ("maximum", "Maximum"), ("minLength", "Min length"),
                         ("maxLength", "Max length"), ("pattern", "Pattern")):
        if field in schema:
            yield f"{label} {literal(schema[field])}"
    for rule in schema.get("x-kubernetes-validations", []):
        yield "CEL check " + literal(rule["rule"])


def rows(parent, prefix=""):
    for name, schema in sorted(parent.get("properties", {}).items()):
        if not prefix and name not in ("spec", "status"):
            continue
        path = prefix + name
        nested = schema.get("items", schema)
        kind = schema["type"]
        if "items" in schema:
            kind = f'{nested["type"]}[]'
        required = "Yes" if name in parent.get("required", []) else "No"
        rules = list(constraints(schema))
        if nested is not schema:
            rules.extend(constraints(nested))
        notes = [escape(schema.get("description", ""))] + rules
        details = "<br>".join(cell(note) for note in notes if note)
        yield f"| `{path}` | {kind} | {required} | {details} |"
        yield from rows(nested, path + ("[]." if "items" in schema else "."))


def render():
    yield "# API reference"
    yield ""
    yield "Generated from the served Kubernetes CRDs by `make docs`. Each required field applies when its parent is present. Array entries use `[]`. The controller owns status."
    specs = [yaml.safe_load(path.read_text())["spec"] for path in Path("config/crd/bases").glob("*.yaml")]
    if not specs:
        raise RuntimeError("No CRDs found")
    for spec in sorted(specs, key=lambda item: (item["names"]["kind"] != "SecretContract", item["names"]["kind"])):
        schemas = [v["schema"] for v in spec["versions"] if v["served"]]
        if any(schema != schemas[0] for schema in schemas):
            raise RuntimeError("Schema drift requires explicit conversion")
        for version in spec["versions"]:
            if not version["served"]:
                continue
            yield ""
            yield f'## {spec["names"]["kind"]} {version["name"]}'
            yield ""
            yield f'`{spec["group"]}/{version["name"]}` · {spec["scope"]} · `{spec["names"]["plural"]}`'
            yield ""
            yield "| Field | Type | Required | Meaning and constraints |"
            yield "| --- | --- | --- | --- |"
            yield from rows(version["schema"]["openAPIV3Schema"])


if __name__ == "__main__":
    Path("docs/api.md").write_text("\n".join(render()) + "\n")
