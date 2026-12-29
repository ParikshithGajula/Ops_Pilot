# OpsPilot

OpsPilot is a support ticket app. It sorts incoming requests, assigns them to a teammate and keeps a record of what happened.

For example, if someone reports a duplicate charge, OpsPilot routes the ticket to billing. A person still has to approve or reject the refund.

## [Try the demo](https://parikshithgajula.github.io/Ops_Pilot/)

Click **Review a $49 refund** to open a sample ticket. Check who it went to, approve the refund and see the result in **Activity**.

To change who gets the next ticket, open **Workflows**, edit **Assign Alex Kim** and publish. Create a new ticket about a duplicate charge to test your change.

The demo simulates routing and payments in your browser. Refresh to reset the sample data.

## Run locally

With Docker Compose and Python 3.11 installed, run these commands from the project folder.

```sh
python setup.py
docker compose up -d --build --wait
```

Open [localhost:8090](http://127.0.0.1:8090) and sign in with the `ADMIN_KEY` value from `.env`. Use sample data only.

The local app uses React, Go, PostgreSQL and a Python classifier. The [technical guide](docs/GUIDE.md) covers the routing logic, tests and optional services.

Built with AI coding assistance.
