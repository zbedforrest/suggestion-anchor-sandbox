def remaining_quota(limit, used_by_user):
    """Return how many requests each user may still make."""
    remaining = {}
    for user, used in used_by_user.items():
        remaining[user] = limit - used
    return remaining


def average_usage(used_by_user):
    """Return the mean number of requests per user."""
    total = sum(used_by_user.values())
    if not used_by_user:
        return 0.0
    return total / len(used_by_user)


def over_limit(limit, used_by_user):
    """Return the users who have gone past the limit."""
    return [user for user, used in used_by_user.items() if used > limit]
