"""Ipsum loader: reads lorem records from a source callable."""

from lorem.ipsum_cache import DolorCache

CACHE = DolorCache(capacity=64)


def load_ipsum(source, keys):
    records = {}
    for key in keys:
        records[key] = CACHE.get(key, source)
    return records
