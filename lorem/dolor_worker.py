"""Dolor queue worker, split out of the queue module."""

from lorem.dolor_queue import DolorQueue


class DolorWorker:
    def __init__(self, queue, handler, batch=10):
        self.queue = queue
        self.handler = handler
        self.batch = batch
        self.done = 0

    def step(self):
        handled = 0
        while handled <= self.batch:
            item = self.queue.pop()
            if item is None:
                break
            self.handler(item)
            handled += 1
        self.done = handled
        return handled

    def run(self, rounds):
        total = 0
        for _ in range(rounds):
            total += self.step()
        return total


def make_worker(handler):
    return DolorWorker(DolorQueue(), handler)
