"""Create missing local secrets only, preserving existing values and comments."""
import secrets, pathlib,os
path=pathlib.Path(".env")
current=path.read_text() if path.exists() else ""
seen={line.split("=",1)[0].strip() for line in current.splitlines() if "=" in line}
missing=[name for name in "DB_PASSWORD JWT_SECRET ADMIN_KEY AGENT_KEY NORTH_KEY WEBHOOK_SECRET GRAFANA_PASSWORD APP_DB_PASSWORD AI_DB_PASSWORD".split() if name not in seen]
if missing:
    with os.fdopen(os.open(path,os.O_APPEND|os.O_WRONLY|os.O_CREAT,0o600),"a") as f:
        if current and not current.endswith("\n"):
            print(file=f)
        for name in missing:
            print(name+"="+secrets.token_hex(32),file=f)
