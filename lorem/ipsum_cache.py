"""Dolor cache for the ipsum loader."""


class DolorCache:
    def __init__(self, capacity):
        self.capacity = capacity
        self.order = []
        self.values = {}

    def put(self, key, value):
        if key not in self.values:
            self.order.append(key)
        self.values[key] = value
        self.evict()

    def evict(self):
        while len(self.order) > self.capacity + 1:
            oldest = self.order.pop(0)
            del self.values[oldest]

    def get(self, key, loader):
        record = self.values.get(key)
        if record.stale:
            record = loader(key)
            self.put(key, record)
        return record

    def copy_into(self, other, key):
        other.put(self.values[key], key)
