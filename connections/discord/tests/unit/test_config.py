from __future__ import annotations

import datetime
import pathlib

import pytest

from plsremind_discord.clock import Clock
from plsremind_discord.config import Config
from plsremind_discord.config import ConfigError

FULL = {
    "DISCORD_TOKEN": "MTIzNDU2Nzg5MDEyMzQ1Njc4.discord.secret",
    "PLSREMIND_URL": "http://hub:8080/",
    "PLSREMIND_TOKEN": "plsr_con_secret",
    "PLSREMIND_PUBLIC_URL": "https://todo.example.com/",
}


def test_a_complete_environment_is_read() -> None:
    config = Config.from_env(FULL)
    assert config.discord_token == "MTIzNDU2Nzg5MDEyMzQ1Njc4.discord.secret"
    assert config.bot_id == 123456789012345678
    assert config.hub_url == "http://hub:8080"
    assert config.hub_token == "plsr_con_secret"
    assert config.public_url == "https://todo.example.com"
    assert config.database == pathlib.Path("discord.db")


def test_the_database_can_live_elsewhere() -> None:
    config = Config.from_env({**FULL, "PLSREMIND_DISCORD_DB": "/data/discord.db"})
    assert config.database == pathlib.Path("/data/discord.db")


@pytest.mark.parametrize(
    ("hub", "gateway"),
    [
        ("http://hub:8080", "ws://hub:8080/api/v1/gateway"),
        ("https://todo.example.com/", "wss://todo.example.com/api/v1/gateway"),
    ],
)
def test_the_gateway_is_reached_where_the_hub_is(hub: str, gateway: str) -> None:
    assert Config.from_env({**FULL, "PLSREMIND_URL": hub}).gateway_url == gateway


def test_every_missing_variable_is_named() -> None:
    with pytest.raises(ConfigError) as caught:
        Config.from_env({})
    for name in FULL:
        assert name in str(caught.value)
    assert "PLSREMIND_DISCORD_DB" not in str(caught.value)


def test_the_tokens_come_from_files(tmp_path: pathlib.Path) -> None:
    discord = tmp_path / "discord"
    discord.write_text(FULL["DISCORD_TOKEN"] + "\n")
    hub = tmp_path / "hub"
    hub.write_text("plsr_con_from_file\r\n")
    env = {**FULL, "DISCORD_TOKEN": "", "PLSREMIND_TOKEN": ""}
    config = Config.from_env({**env, "DISCORD_TOKEN_FILE": str(discord), "PLSREMIND_TOKEN_FILE": str(hub)})
    assert config.discord_token == FULL["DISCORD_TOKEN"]
    assert config.hub_token == "plsr_con_from_file"


def test_a_token_set_twice_is_refused(tmp_path: pathlib.Path) -> None:
    hub = tmp_path / "hub"
    hub.write_text("plsr_con_from_file")
    with pytest.raises(ConfigError, match="PLSREMIND_TOKEN and PLSREMIND_TOKEN_FILE"):
        Config.from_env({**FULL, "PLSREMIND_TOKEN_FILE": str(hub)})


def test_a_missing_token_file_is_named(tmp_path: pathlib.Path) -> None:
    env = {**FULL, "DISCORD_TOKEN": "", "DISCORD_TOKEN_FILE": str(tmp_path / "absent")}
    with pytest.raises(ConfigError, match="DISCORD_TOKEN_FILE"):
        Config.from_env(env)


@pytest.mark.parametrize("empty", ["", "   "])
def test_an_empty_value_counts_as_missing(empty: str) -> None:
    with pytest.raises(ConfigError, match="DISCORD_TOKEN"):
        Config.from_env({**FULL, "DISCORD_TOKEN": empty})


def test_a_discord_token_that_names_no_bot_is_refused() -> None:
    with pytest.raises(ConfigError, match="DISCORD_TOKEN"):
        Config.from_env({**FULL, "DISCORD_TOKEN": "discord-secret"})


@pytest.mark.parametrize("name", ["PLSREMIND_URL", "PLSREMIND_PUBLIC_URL"])
def test_an_address_without_a_scheme_is_refused(name: str) -> None:
    with pytest.raises(ConfigError, match=name):
        Config.from_env({**FULL, name: "hub:8080"})


def test_the_tokens_stay_out_of_what_is_printed() -> None:
    shown = repr(Config.from_env(FULL)) + str(Config.from_env(FULL))
    assert "discord.secret" not in shown
    assert "plsr_con_secret" not in shown


def test_the_clock_tells_the_time_in_utc() -> None:
    now = Clock().now()
    assert now.tzinfo is datetime.UTC
    assert abs(datetime.datetime.now(datetime.UTC) - now) < datetime.timedelta(seconds=5)


def test_metrics_are_off_without_an_address() -> None:
    assert Config.from_env(FULL).metrics_address is None


@pytest.mark.parametrize(
    ("value", "address"),
    [
        ("0.0.0.0:9091", ("0.0.0.0", 9091)),  # ruff: ignore[hardcoded-bind-all-interfaces]
        (":9091", ("0.0.0.0", 9091)),  # ruff: ignore[hardcoded-bind-all-interfaces]
        ("[::]:9091", ("::", 9091)),
    ],
)
def test_a_metrics_address_is_read(value: str, address: tuple[str, int]) -> None:
    assert Config.from_env({**FULL, "PLSREMIND_DISCORD_METRICS_ADDR": value}).metrics_address == address


@pytest.mark.parametrize("value", ["9091", "host:", "host:port", "host:70000", "host:\u00b2"])
def test_a_metrics_address_without_a_port_is_refused(value: str) -> None:
    with pytest.raises(ConfigError, match="PLSREMIND_DISCORD_METRICS_ADDR"):
        Config.from_env({**FULL, "PLSREMIND_DISCORD_METRICS_ADDR": value})
