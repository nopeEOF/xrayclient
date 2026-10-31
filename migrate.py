#!/usr/bin/env python3
"""
Migrate users from vbox SQLite DB to xrayclient.
Usage: python3 migrate.py <old_db_path> [--run]
  --run   actually execute the commands (default: just print)
"""

import sqlite3
import math
import datetime
import subprocess
import sys

XRAYCLIENT = "./xrayclient"
DEFAULT_DAYS = 365


def bytes_to_gb(b):
    if b == -1:
        return -1
    return math.ceil(b / (1024 ** 3))


def remaining_days(expire_str):
    if not expire_str:
        return DEFAULT_DAYS
    try:
        expire_dt = datetime.datetime.fromisoformat(str(expire_str))
        days = (expire_dt - datetime.datetime.utcnow()).days
        return max(1, days)
    except Exception:
        return DEFAULT_DAYS


def main():
    if len(sys.argv) < 2:
        print(f"Usage: {sys.argv[0]} <old_db.sqlite> [--run]")
        sys.exit(1)

    db_path = sys.argv[1]
    execute = "--run" in sys.argv

    conn = sqlite3.connect(db_path)
    rows = conn.execute(
        "SELECT email, uuid, protocol, traffic, expire FROM users WHERE active = 1"
    ).fetchall()
    conn.close()

    print(f"Found {len(rows)} active users\n")

    for email, uuid, protocol, traffic, expire in rows:
        traffic_gb = bytes_to_gb(traffic)
        days = remaining_days(expire)

        if protocol == "vmess":
            cmd = [XRAYCLIENT, "user", "add-vmess",
                   "-e", email, "-u", uuid,
                   "-t", str(traffic_gb), "-d", str(days)]
        elif protocol == "vless":
            cmd = [XRAYCLIENT, "user", "add-vless",
                   "-e", email, "-u", uuid,
                   "-t", str(traffic_gb), "-d", str(days)]
        else:
            print(f"  skip {email}: unsupported protocol '{protocol}'")
            continue

        print("  " + " ".join(cmd))

        if execute:
            result = subprocess.run(cmd, capture_output=True, text=True)
            if result.returncode != 0:
                print(f"    ERROR: {result.stderr.strip()}")
            else:
                print(f"    OK")


if __name__ == "__main__":
    main()
