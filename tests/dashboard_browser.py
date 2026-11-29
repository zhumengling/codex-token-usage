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
        endpoints:[...source.endpoints,{family:'OpenAI',name:'a6 ds flash',requests:0,failed:0,last:0},
                   {family:'OpenAI',name:'Another compatible endpoint',requests:0,failed:0,last:0}]};
      renderHome();
      homeData=source;
    }""")
    expect(page.locator("#home-pools h3")).to_have_text(["Gemini","Codex"])
    expect(page.locator("#home-endpoints h3")).to_have_text(["Codex","OpenAI 兼容"])
    families=page.locator("#home-endpoints .module-family")
    expect(families.nth(1).locator(".module-link")).to_have_text(["a6 ds flash","Another compatible endpoint"])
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
    page.go_back()
    expect(card).to_be_focused()
    page.locator("#window").select_option("7d")
    page.wait_for_function("homeData.window === '7d'")
    page.locator("#refresh").click()
    expect(page.locator("#window")).to_have_value("7d")
    page.locator("#window").select_option("24h")
    page.wait_for_function("homeData.window === '24h'")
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
    assert not errors, errors
    second.close()
    context.close()

