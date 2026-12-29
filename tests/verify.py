from smoke import config
from urllib.request import Request,urlopen
import json,base64
auth=base64.b64encode(("admin:"+config["GRAFANA_PASSWORD"]).encode()).decode()
with urlopen(Request("http://127.0.0.1:3000/api/dashboards/uid/opspilot",headers={"Authorization":"Basic "+auth})) as r:
    assert len(json.load(r)["dashboard"]["panels"])==4
with urlopen("http://127.0.0.1:9090/api/v1/query?query=up") as r:
    assert json.load(r)["data"]["result"][0]["value"][1]=="1"
print("PASS monitoring")