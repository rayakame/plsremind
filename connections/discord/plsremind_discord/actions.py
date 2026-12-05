from __future__ import annotations

import contextlib
import datetime

import plsremind

from plsremind_discord.hub import Hub


async def remind_me(
    hub: Hub,
    user: plsremind.ID,
    *,
    title: str,
    note: str,
    at: datetime.datetime,
    list_id: plsremind.ID | None = None,
    priority: plsremind.Priority | None = None,
) -> plsremind.Item:
    """Make an item due at `at` that reminds only then, not by its plan. If the reminder fails, the item goes again."""
    # The plan's nagging after the deadline would also outrun every snooze, so only own reminders fire.
    item = await hub.add(
        user,
        title=title,
        note=note,
        list_id=list_id,
        priority=priority,
        due_at=at,
        reminder_override=plsremind.ReminderOverride(mode=plsremind.OverrideMode.OFF),
    )
    try:
        await hub.remind(user, item.id, at)
    except BaseException:
        with contextlib.suppress(plsremind.PlsremindError):
            await hub.delete(user, item.id)
        raise
    return item
