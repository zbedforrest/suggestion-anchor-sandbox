"""Ipsum loader: reads lorem records from a source callable."""


def load_ipsum(source, keys):
    records = {}
    for key in keys:
        records[key] = source(key)
    return records
