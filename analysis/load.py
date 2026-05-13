"""Load experiment JSONL results into pandas DataFrames."""
import json
import pathlib
import pandas as pd


def load_results(path: str | pathlib.Path) -> pd.DataFrame:
    """Load all JSONL files under path into a single DataFrame.

    Each line is one run record. Nested dicts (condition, result) are
    flattened with underscore-separated keys: condition_gomaxprocs, etc.
    """
    path = pathlib.Path(path)
    records = []

    files = sorted(path.glob("*.jsonl")) if path.is_dir() else [path]
    for fpath in files:
        with open(fpath) as f:
            for line in f:
                line = line.strip()
                if not line:
                    continue
                record = json.loads(line)
                flat = _flatten(record)
                records.append(flat)

    if not records:
        return pd.DataFrame()

    df = pd.DataFrame(records)
    return df


def load_tool_results(path: str | pathlib.Path) -> pd.DataFrame:
    """Load tool-comparison JSONL results."""
    path = pathlib.Path(path)
    records = []

    pattern = "*-tools.jsonl"
    files = sorted(path.glob(pattern)) if path.is_dir() else [path]
    for fpath in files:
        with open(fpath) as f:
            for line in f:
                line = line.strip()
                if not line:
                    continue
                records.append(json.loads(line))

    return pd.DataFrame(records) if records else pd.DataFrame()


def _flatten(d: dict, prefix: str = "") -> dict:
    """Recursively flatten nested dict with underscore-joined keys."""
    out = {}
    for k, v in d.items():
        key = f"{prefix}{k}" if not prefix else f"{prefix}_{k}"
        if isinstance(v, dict):
            out.update(_flatten(v, key))
        else:
            out[key] = v
    return out
