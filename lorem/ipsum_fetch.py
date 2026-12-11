"""Ipsum fetch with retry and backoff."""

import time


def fetch_ipsum(source, key, retries=3, base=0.5):
    delay = base
    for attempt in range(retries):
        try:
            return source(key)
        except Exception:
            time.sleep(delay)
            delay = delay * 2
    return None


def fetch_many(source, keys, retries=3):
    results = {}
    for key in keys:
        results[key] = fetch_ipsum(source, key, retries, retries)
    return results
