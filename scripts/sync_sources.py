"""Compare Wangdian API names and paging modes with local SDKs, without executing them."""

import argparse
import csv
import io
import json
from pathlib import Path
import re
import sys
import tempfile


CATALOG = Path(__file__).resolve().parents[1] / "cmd" / "sdkgen"
VERSION = (CATALOG / "version.txt").read_text().strip()
OUTPUT = CATALOG / "sources.csv"
PHP = re.compile(r"->(call|pageCall)\s*\(\s*['\"]([\w.]+)", re.I)
PYTHON = re.compile(r"\.(call|page_call)\s*\(\s*['\"]([\w.]+)")
CSHARP = re.compile(r'(\[Api\s*\(\s*"([\w.]+)"[^)]*\))')
JAVA = re.compile(r'(@Api\s*\(\s*(?:value\s*=\s*)?"([\w.]+)"[^)]*\))')


def scan(directory, pattern, expression):
    methods = {}
    for path in directory.rglob(pattern):
        source = path.read_text(encoding="utf-8", errors="replace")
        source = re.sub(r"^\s*(?://|#).*", "", source, flags=re.M)
        for declaration, method in expression.findall(source):
            # ScriptTest.cs declares a local extension called testadd.
            if "." not in method:
                continue
            if expression in (PHP, PYTHON):
                paged = declaration.lower().startswith("page")
            else:
                paged = "true" in declaration.split('"')[-1]
            mode = "page" if paged else "call"
            if methods.setdefault(method, mode) != mode:
                raise ValueError(f"{path}: {method} has conflicting paging modes")
    if not methods:
        raise ValueError(f"No methods found under {directory}")
    return methods


def snapshot(root, legacy):
    sources = {
        "PHP": scan(root / f"WdtSDK_php_{VERSION}", "*.php", PHP),
        "Python": scan(root / f"WdtSDK_Python_{VERSION}", "*.py", PYTHON),
        "CSharp": scan(root / f"WdtSDK_CSharp_{VERSION}/WdtClient/api", "*.cs", CSHARP),
        "Java": scan(root / "java/WdtSDK/src/cn/wangdian/erp/sdk/api", "*.java", JAVA),
        "LegacyPHP": scan(legacy / "src/Api", "*.php", PHP),
    }
    operations = json.loads((CATALOG / "catalog.json").read_text(encoding="utf-8"))
    documented = {op["method"]: "page" if op["paged"] else "call" for op in operations}
    names = set(documented).union(*sources.values())
    output = io.StringIO()
    writer = csv.writer(output, lineterminator="\n")
    writer.writerow(["method", *sources])
    for name in sorted(names):
        flags = [methods.get(name, "-") for methods in sources.values()]
        if len(set(flags + [documented.get(name, "-")]) - {"-"}) > 1:
            raise ValueError(f"{name}: paging mismatch between catalog and SDKs {flags}")
        writer.writerow([name, *flags])
    for language, methods in sources.items():
        print(f"{language}: {len(methods)}")
    print(f"Documented: {len(documented)}, total: {len(names)}")
    return output.getvalue()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, default=Path(".upstream"))
    parser.add_argument("--legacy", type=Path, default=Path("../wangdian-sdk-php"))
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    result = snapshot(args.source, args.legacy)
    if OUTPUT.exists() and OUTPUT.read_text(encoding="utf-8") == result:
        return
    if args.check:
        sys.exit("sources.csv differs from the local SDKs")
    with tempfile.TemporaryDirectory(dir=CATALOG) as tmp:
        updated = Path(tmp) / OUTPUT.name
        updated.write_text(result, encoding="utf-8")
        updated.replace(OUTPUT)


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError) as error:
        sys.exit(str(error))
