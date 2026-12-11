"""Amet writes in batches."""


class AmetBatcher:
    def __init__(self, write, size=20):
        self.write = write
        self.size = size
        self.pending = []

    def add(self, row):
        self.pending.append(row)
        if len(self.pending) > self.size:
            self.flush()

    def flush(self):
        self.write(self.pending)
        self.pending = []

    def close(self):
        self.pending = []
