import csv
import io
import json
import os
import sys
import tempfile
from pathlib import Path

from playwright.sync_api import expect, sync_playwright


base = sys.argv[1]
dashboard = base + "/v0/resource/plugins/codex-token-usage/dashboard"
secret = "fixture-management-secret"
launch = {"headless": True}
if os.environ.get("CPA_BROWSER_EXECUTABLE"):
    launch["executable_path"] = os.environ["CPA_BROWSER_EXECUTABLE"]


def login(page):
    page.goto(dashboard)
    page.locator("#key").fill(secret)
    page.locator("#refresh").click()
    page.wait_for_function("localStorage.getItem('cpa_token_usage_device_key') === 'fixture-management-secret'")


with tempfile.TemporaryDirectory() as directory, sync_playwright() as runtime:
    profile = str(Path(directory) / "first")
    context = runtime.chromium.launch_persistent_context(profile, **launch)
    login(context.new_page())
    context.close()
    context = runtime.chromium.launch_persistent_context(profile, **launch)
    page = context.new_page()
    errors = []
    page.on("pageerror", lambda error: errors.append(str(error)))
    business = []
    page.on("request", lambda req: business.append(req.url) if "/v0/management/" in req.url else None)
    page.goto(dashboard)
    page.wait_for_function("typeof homeData !== 'undefined' && homeData?.version")
    expect(page.locator("#page-title")).to_have_text("首页")
    assert len(business) == 1 and "view=overview" in business[0], business
    expect(page.locator("#home-endpoints .module-card")).to_have_count(2)
    expect(page.locator("#home-endpoints h3")).to_have_text("Codex")
    page.evaluate("""() => {
      const source=homeData;
      homeData={...source, pools:['codex','gemini'].map(name=>({name,total:1,states:{available:1}})),
        endpoints:[...source.endpoints,...['a6 ds flash','mimo','deepseek','openrouter','Fixture gateway'].map(name=>({family:'OpenAI',name,requests:0,failed:0,last:0}))]};
      renderHome();
      homeData=source;
    }""")
    expect(page.locator("#home-pools h3")).to_have_text(["Gemini","Codex"])
    expect(page.locator("#home-endpoints h3")).to_have_text(["Codex","OpenAI 兼容"])
    families=page.locator("#home-endpoints .module-family")
    expect(families.nth(1).locator(".module-link")).to_have_count(5)
    for width in [390,1440]:
        page.set_viewport_size({"width":width,"height":900})
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    assert families.nth(1).bounding_box()["y"] >= families.first.bounding_box()["y"] + families.first.bounding_box()["height"]
    page.evaluate("renderHome()")
    card = page.locator("#home-endpoints .module-link").first
    card.focus()
    card.press("Enter")
    expect(page.locator("#back-home")).to_have_count(0)
    expect(page.locator("#attention")).to_have_count(0)
    metrics = page.locator(".page-on section.extra-metrics")
    expect(metrics.get_by_role("heading", name="更多指标")).to_be_visible()
    expect(metrics.get_by_text("输入 Token", exact=True)).to_be_visible()
    expect(page.locator("details.extra-metrics")).to_have_count(0)
    pending=page.locator(".page-on .pending-details")
    expect(pending).to_be_visible()
    pending.locator("summary").click()
    expect(pending.locator(".rate-link").first).to_be_visible()
    for width in [390,1440]:
        page.set_viewport_size({"width":width,"height":900})
        pending.locator(".rate-link").first.click()
        expect(page.locator("#rate-form")).to_be_visible()
        form=page.locator("#rate-form")
        form.locator("[name=input]").fill("2")
        form.locator("[name=output]").fill("3")
        form.locator("button[type=submit]").click()
        expect(page.locator("#rate-message")).to_contain_text("可回填请求")
        expect(form.locator("button[type=submit]")).to_have_text("保存费率")
        form.locator("[name=input]").fill("4")
        expect(form.locator("button[type=submit]")).to_have_text("预览回填")
        expect(page.locator("#rate-message")).to_be_empty()
        assert page.evaluate("""() => {
          const list=document.createElement('dl');
          list.innerHTML=priceFields({InputMissing:true,Prompt:0,Completion:0});
          const prices=Array.from(list.querySelectorAll('dd'),x=>x.textContent);
          return prices[0]==='等待报价' && prices[1].includes('0 USD') && prices[2]==='等待报价';
        }""")
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
        page.locator("#rate-close").click()
    category=page.locator(".page-on select[id$='-failure-kind']")
    category.select_option("unknown")
    page.wait_for_function("activeProviderReport.report.recent.every(r=>r.failure_category==='unknown')")
    category.select_option("")
    page.go_back()
    expect(card).to_be_focused()
    page.locator("#window").select_option("7d")
    page.wait_for_function("homeData.window === '7d'")
    page.locator("#refresh").click()
    expect(page.locator("#window")).to_have_value("7d")
    page.locator("#window").select_option("24h")
    page.wait_for_function("homeData.window === '24h'")
    # Synthetic observations cover duplicate deliveries, cross-credential sessions and old hosts.
    page.evaluate("""() => {
      const body=document.createElement('tbody');
      body.id='session-fixture';
      document.body.append(body);
      const row=(session_ref,credential_ref)=>({execution:{session_ref,credential_ref}});
      renderRecent(body.id,[row('s','a'),row('s','a'),row('s','b'),row('other','c'),{}],'codex');
    }""")
    expect(page.locator("#session-fixture .warn").filter(has_text="本页同一会话使用多个凭据")).to_have_count(3)
    page.locator("#session-fixture").evaluate("(el)=>el.remove()")
    page.emulate_media(color_scheme="dark")
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    page.emulate_media(color_scheme="light")
    expect(page.locator("#key")).to_be_hidden()
    assert page.locator("#provider-pages [data-page]").count() == 0
    page.set_viewport_size({"width": 390, "height": 844})
    page.locator("#nav-toggle").click()
    page.locator(".tab[data-target='providers']").click()
    expect(page.locator("#page-title")).to_have_text("历史用量")
    expect(page.locator(".page-on section.extra-metrics").get_by_text("输入 Token", exact=True)).to_be_visible()
    expect(page.locator("#navigation")).to_be_hidden()
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    page.set_viewport_size({"width": 1280, "height": 800})
    page.locator("#language").select_option("en")
    expect(page.locator("html")).to_have_attribute("lang", "en")
    page.locator("#language").select_option("zh")
    second = runtime.chromium.launch_persistent_context(str(Path(directory) / "second"), **launch)
    other = second.new_page()
    login(other)
    for tab, endpoint in [(page, "A"), (other, "B")]:
        tab.locator(".tab[data-provider]").filter(has_text="Fixture " + endpoint).click()
        assert tab.locator("#provider-pages [data-page]").count() == 1
        expect(tab.locator(".page-on button[id$='-edit-budget']")).to_be_enabled()
    for tab, amount in [(page, "17"), (other, "23")]:
        tab.once("dialog", lambda dialog, value=amount: dialog.accept(value))
        tab.locator(".page-on button[id$='-edit-budget']").click()
    for tab, endpoint, amount in [(page, "A", 17), (other, "B", 23)]:
        tab.wait_for_function("([id,amount])=>fetch(providerReportApi+'?provider='+encodeURIComponent('Codex · Fixture '+id),{headers:{Authorization:'Bearer '+managementKey()}}).then(r=>r.json()).then(r=>r.budget.limit_usd===amount)", arg=[endpoint, amount])
    if page.locator("#nav-toggle").is_visible():
        page.locator("#nav-toggle").click()
    page.locator(".rail [data-target='overview']").click()
    failed = page.locator("#home-endpoints .module-card").filter(has_text="Fixture A").locator(".module-state")
    failed.click()
    page.wait_for_function("activeProviderReport?.report?.recent?.length && activeProviderReport.report.recent.every(row=>row.failed)")
    for fmt in ["csv", "json"]:
        result = page.request.get(base + "/v0/management/plugins/codex-token-usage/export",
                                  params={"type": "providers", "window": "24h", "format": fmt},
                                  headers={"Authorization": "Bearer " + secret})
        assert result.ok
        rows = result.json() if fmt == "json" else csv.DictReader(io.StringIO(result.text().lstrip("\ufeff")))
        row = next(r for r in rows if r["provider"] == "Codex · Fixture A")
        assert row["primary_used_percent"] == "0" and row["primary_expires_at"] and row["primary_status"] == "valid"
    page.locator("#auth-import-open").click()
    sample = json.dumps([{"access_token": "fixture", "email": "first@example.test"}, {"access_token": "fixture", "email": "second@example.test"}])
    page.locator("#auth-import-text").fill(sample)
    calls = []

    def import_response(route):
        body = route.request.post_data_json
        calls.append(body)
        outcomes = ["imported", "failed"] if len(calls) == 1 else ["imported"]
        rows = [{"index": index, "outcome": outcome, "file_name": str(index)} for index, outcome in zip(([1, 2] if len(calls) == 1 else [2]), outcomes)]
        route.fulfill(json={"items": rows, "detected": len(rows), "failed": outcomes.count("failed"), "imported": 1})

    page.route("**/auth-import/commit", import_response)
    page.on("dialog", lambda dialog: dialog.accept())
    page.locator("#auth-import-commit").click()
    page.locator("#auth-import-retry").click()
    expect(page.locator("#auth-import-retry")).to_be_hidden()
    assert calls[1]["only_indexes"] == [2] and not calls[1]["overwrite"]
    page.locator("#auth-import-close").click()
    page.evaluate("keyEl.value='new-fixture';rejectManagementKey('old-fixture')")
    assert page.locator("#key").input_value() == "new-fixture"
    page.locator("#forget-key").click()
    expect(page.locator("#key")).to_be_visible()
    assert page.evaluate("localStorage.getItem(deviceKey)") is None
    # Reopen with a credential that the host no longer accepts.
    page.evaluate("localStorage.setItem(deviceKey,'expired-fixture')")
    page.reload()
    expect(page.locator("#key")).to_be_visible()
    page.wait_for_function("localStorage.getItem(deviceKey) === null")
    page.locator("#remember-key").uncheck()
    page.locator("#key").fill(secret)
    page.locator("#refresh").click()
    page.wait_for_function("homeData?.version")
    assert page.evaluate("localStorage.getItem(deviceKey)") is None
    page.route("**/v0/management/auth-files", lambda route: route.fulfill(json={"files": [
        {"name": "fixture.json", "provider": "codex", "cooldowns": [
            {"scope": "credential", "reason": "credential_quota", "retry_at": "2099-01-01T01:00:00Z", "http_status": 429},
            {"scope": "model", "model_key": "model-only", "reason": "quota", "retry_at": "2099-01-01T02:00:00Z"},
            {"scope": "model", "model_key": "expired", "retry_at": "2000-01-01T00:00:00Z"}]},
        {"name": "other.json", "provider": "other", "cooldowns": [{"retry_at": "2099-01-01T01:00:00Z"}]}
    ]}))
    page.evaluate("navigate('codex')")
    expect(page.locator("#account-429-bans")).to_have_text("1")
    page.locator("#autoban-release-card").click()
    expect(page.locator(".native-cooldown")).to_have_count(2)
    expect(page.locator(".native-cooldown").first).to_contain_text("整个凭证")
    expect(page.locator(".native-cooldown").last).to_contain_text("model-only")
    for control in ["all", "selected", "select-page"]:
        expect(page.locator("#autoban-release-" + control)).to_be_hidden()
    for width in [390, 1440]:
        page.set_viewport_size({"width": width, "height": 900})
        assert page.locator("#autoban-release-list").evaluate("el => el.scrollWidth <= el.clientWidth")
    page.unroute("**/v0/management/auth-files")
    page.route("**/v0/management/auth-files", lambda route: route.fulfill(status=503))
    page.locator("#autoban-release-refresh").click()
    expect(page.locator("#account-429-bans")).to_have_text("—")
    expect(page.locator("#autoban-release-status")).to_contain_text("无法读取")
    assert not errors, errors
    second.close()
    context.close()

