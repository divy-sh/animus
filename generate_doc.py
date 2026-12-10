import argparse
import re
import subprocess
from pathlib import Path


def _read_go_string(value):
    """Decode the escape sequences used by the common Go string literals."""
    return (
        value.replace(r"\n", "\n")
        .replace(r"\t", "\t")
        .replace(r"\r", "\r")
        .replace(r"\"", '"')
        .replace(r"\\", "\\")
    )


def extract_commands_and_docs(file_path):
    """
    Extract command names, documentation, and types from command source files.

    file_path may be a Go file or a directory. Directory inputs are scanned
    recursively for Go source files.
    """
    path = Path(file_path)
    if path.is_dir():
        files = sorted(path.rglob("*.go"))
    else:
        files = [path]

    commands = []
    seen = set()

    for source_file in files:
        content = source_file.read_text(encoding="utf-8")

        # Legacy RegisterCommand(name, handler, `documentation`, ...) support.
        register_pattern = re.compile(
            r'RegisterCommand\(\s*"([^"]+)"\s*,\s*([^,\s]+)\s*,\s*`([^`]*)`',
            re.DOTALL,
        )
        for command, func_name, doc in register_pattern.findall(content):
            command_type = determine_command_type(func_name)
            if command not in seen:
                seen.add(command)
                commands.append({
                    "name": command,
                    "doc": doc.strip(),
                    "type": command_type,
                })

        # Declarative CommandSpec definitions: Name: "PING", Doc: "..."
        name_pattern = re.compile(r'\bName:\s*"([^"]+)"')
        name_matches = list(name_pattern.finditer(content))
        for index, name_match in enumerate(name_matches):
            section_end = (
                name_matches[index + 1].start()
                if index + 1 < len(name_matches)
                else len(content)
            )
            section = content[name_match.end():section_end]

            doc_match = re.search(r'\bDoc:\s*"(?:[^"\\]|\\.)*"', section)
            doc = name_match.group(1)
            if doc_match:
                literal = doc_match.group(0).split(":", 1)[1].strip()
                doc = _read_go_string(literal[1:-1])

            command = name_match.group(1)
            if command not in seen:
                seen.add(command)
                commands.append({
                    "name": command,
                    "doc": doc.strip(),
                    "type": determine_command_type(command),
                })

    return commands


def determine_command_type(func_name):
    """
    Determines the command type based on the function name.

    Args:
        func_name (str): The name of the function associated with the commandhandler.

    Returns:
        str: The command type.
    """
    name = func_name.upper()
    if name == "HELP":
        return "Help"
    if name.startswith("AR"):
        return "Array"
    if name.startswith("H") or name.startswith("HASH"):
        return "Hash"
    if name.startswith(("R", "L", "BL")):
        return "List"
    if name.startswith("S") and not name.startswith(("SET", "SETRANGE", "SETEX", "SETNX", "STR")):
        return "Set"
    return "String"


def generate_doc_go(commands, output_file_path):
    """
    Generates a doc.go file with the extracted commands, documentation, and types.

    Args:
        commands (list): A list of dictionaries containing command names, documentation, and types.
        output_file_path (str): The path to the output doc.go file.
    """
    with open(output_file_path, 'w') as f:
        f.write("/*\n")
        f.write("Package animus provides an in-memory database (similar to Redis) implemented in Go.\n\n")
        f.write("Animus supports various data types like strings, hashes, and lists, along with features\n")
        f.write("such as expiration handling (TTL, LRU), and basic commands.\n\n")
        f.write("Key Features:\n")

        for command in commands:
            doc = command["doc"].replace("\t", "    ").strip()
            lines = doc.splitlines() or [""]
            f.write(f"  - **{command['name']} ({command['type']})**: {lines[0]}\n")
            for line in lines[1:]:
                f.write(f"    {line.strip()}\n")

        f.write("\nRoadmap:\n")
        f.write("  - Advanced data structures (Sets, Sorted Sets)\n")
        f.write("  - Master-Slave replication\n")
        f.write("  - Pub/Sub for messaging\n")
        f.write("  - Performance optimizations\n")
        f.write("  - Clustering and sharding\n")
        f.write("*/\n")
        f.write("package main\n")


def main():
    parser = argparse.ArgumentParser(description="Generate doc.go from command specifications.")
    parser.add_argument(
        "source",
        nargs="?",
        default="./command",
        help="Go source file or command source directory",
    )
    parser.add_argument(
        "output",
        nargs="?",
        default="doc.go",
        help="Generated Go documentation file",
    )
    parser.add_argument("--no-fmt", action="store_true", help="Do not run gofmt")
    args = parser.parse_args()

    commands = extract_commands_and_docs(args.source)
    generate_doc_go(commands, args.output)
    if not args.no_fmt:
        subprocess.run(["go", "fmt", args.output], check=False)


if __name__ == "__main__":
    main()
