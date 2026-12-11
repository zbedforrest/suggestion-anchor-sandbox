"""Ipsum config: validates dolor config keys."""

from lorem.dolor_queue import normalize_key

ALLOWED = {"limit", "batch", "retry_base"}


def validate_keys(config):
    unknown = []
    for key in config:
        if normalize_key(key) not in ALLOWED:
            unknown.append(key)
    return unknown


def require_valid(config):
    unknown = validate_keys(config)
    if unknown:
        raise ValueError("unknown dolor config keys: " + ", ".join(unknown))
    return config
