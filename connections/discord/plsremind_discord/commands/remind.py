from __future__ import annotations

import lightbulb
import plsremind

from plsremind_discord import actions
from plsremind_discord import modals
from plsremind_discord import texts as texts_
from plsremind_discord import timeparse
from plsremind_discord.commands import common
from plsremind_discord.views import common as views_

loader = lightbulb.Loader()


async def remind(
    ctx: lightbulb.Context,
    tools: common.Tools,
    *,
    when: str,
    what: str,
    note: str | None,
    priority: str | None,
    list_: str | None,
    public: bool,
) -> None:
    who = await common.asking(ctx, tools)
    if who is None:
        return
    say, now = tools.texts, tools.clock.now()
    target = common.pick_list(list_, tools.hub.lists(who.user)) if list_ is not None else None
    if list_ is not None and target is None:
        await common.say(ctx, tools, say("error.unknown_list", who.locale))
        return
    title = what.strip()
    public = common.for_all(ctx, asked=public)
    try:
        at = timeparse.moment(timeparse.parse(when, now=now, zone=who.zone), now=now, zone=who.zone)
        making = actions.remind_me(
            tools.hub,
            who.user,
            title=title,
            note=(note or "").strip(),
            at=at,
            list_id=target.id if target is not None else None,
            priority=plsremind.Priority(priority) if priority is not None else None,
        )
        item, waited = await common.patient(ctx, making)
    except (timeparse.TimeError, plsremind.PlsremindError) as error:
        await common.say(ctx, tools, say(common.problem(error), who.locale))
        return
    shown = views_.plain(title, views_.TITLE_SHOWN)
    text = say("ack.remind", who.locale, when=texts_.stamp(at, "F"), title=shown)
    await common.confirm(ctx, tools, who, text, item, public=public, waited=waited)


@loader.command
class Remind(
    lightbulb.SlashCommand,
    name="command.remind.name",
    description="command.remind.description",
    localize=True,
    integration_types=common.INSTALLS,
    contexts=common.CONTEXTS,
):
    when = lightbulb.string("option.when.name", "option.when.description", localize=True, max_length=modals.WHEN_LIMIT)
    what = lightbulb.string("option.what.name", "option.what.description", localize=True, max_length=500)
    note = lightbulb.string("option.note.name", "option.note.description", localize=True, default=None, max_length=6000)
    priority = lightbulb.string(
        "option.priority.name",
        "option.priority.description",
        localize=True,
        default=None,
        choices=[
            lightbulb.Choice("choice.priority.low", "low", localize=True),
            lightbulb.Choice("choice.priority.normal", "normal", localize=True),
            lightbulb.Choice("choice.priority.high", "high", localize=True),
        ],
    )
    list = lightbulb.string(
        "option.list.name", "option.list.description", localize=True, default=None, autocomplete=common.complete_list
    )
    public_ack = lightbulb.boolean(
        "option.public_ack.name", "option.public_ack.description", localize=True, default=False
    )

    @lightbulb.invoke
    async def invoke(self, ctx: lightbulb.Context, tools: common.Tools) -> None:
        await remind(
            ctx,
            tools,
            when=self.when,
            what=self.what,
            note=self.note,
            priority=self.priority,
            list_=self.list,
            public=self.public_ack,
        )
