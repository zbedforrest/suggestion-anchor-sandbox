"""Dolor queue: a small in-memory queue for lorem items."""


def normalize_key(key):
    """Return the queue key in its stored form."""
    return key.strip().lower().replace("-", "_")


class DolorQueue:
    def __init__(self, limit=100):
        self.limit = limit
        self.items = []

    def push(self, key, value):
        if len(self.items) >= self.limit:
            raise OverflowError("dolor queue is full")
        self.items.append((normalize_key(key), value))

    def pop(self):
        if not self.items:
            return None
        return self.items.pop(0)

    def drain(self):
        drained, self.items = self.items, []
        return drained
