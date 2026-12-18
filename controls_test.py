"""Defensive regression checks for the synthetic local stack."""
from smoke import login, call, base
import subprocess
from urllib.request import Request, urlopen

def check_sessions():
    # Independent sessions must have independent logout.
    a, b = login("AGENT"), login("AGENT")
    assert a != b
    for token in (a, b):
        with urlopen(Request(base+"/api/summary", headers={"Authorization":"Bearer "+token}),timeout=8) as res:
            assert res.headers["Cache-Control"]=="no-store"
            assert res.headers["Referrer-Policy"]=="no-referrer"
            assert "frame-ancestors 'none'" in res.headers["Content-Security-Policy"]
        with urlopen(Request(base+"/api/logout", data=b"", headers={"Authorization":"Bearer "+token}),timeout=8) as res:
            assert res.status==204
        call(token=token,expected=401)

def check_roles():
    sql="""SELECT has_table_privilege('ops_ai','handbook','SELECT') AND
        NOT has_table_privilege('ops_ai','tickets','SELECT') AND
        NOT has_table_privilege('ops_app','events','DELETE') AND
        NOT has_table_privilege('ops_app','handbook','UPDATE') AND
        NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname IN ('ops_ai','ops_app')
        AND (rolsuper OR rolcreatedb OR rolcreaterole));"""
    result=subprocess.check_output(["docker","compose","exec","-T","db","psql","-U","postgres","-Atc",sql], text=True)
    assert result.strip()=="t"
    for svc in ["app","ai"]:
        user=subprocess.check_output(["docker","compose","exec","-T",svc,"id","-u"],text=True)
        assert user.strip()=="65532"

if __name__=="__main__":
    check_sessions()
    check_roles()
    print("PASS independent session revocation, browser headers, database and runtime privileges")