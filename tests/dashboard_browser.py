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
    page.goto(dashboard)
    page.wait_for_function("typeof lastData !== 'undefined' && lastData?.version")
    expect(page.locator("#key")).to_be_hidden()
    second = runtime.chromium.launch_persistent_context(str(Path(directory) / "second"), **launch)
    other = second.new_page()
    login(other)
    for tab, endpoint in [(page, "A"), (other, "B")]:
        tab.locator(".tab[data-provider]").filter(has_text="Fixture " + endpoint).click()
        expect(tab.locator(".page-on button[id$='-edit-budget']")).to_be_enabled()
    for tab, amount in [(page, "17"), (other, "23")]:
        tab.once("dialog", lambda dialog, value=amount: dialog.accept(value))
        tab.locator(".page-on button[id$='-edit-budget']").click()
    for tab, endpoint, amount in [(page, "A", 17), (other, "B", 23)]:
        tab.wait_for_function("([id,amount])=>fetch(providerReportApi+'?provider='+encodeURIComponent('Codex · Fixture '+id),{headers:{Authorization:'Bearer '+managementKey()}}).then(r=>r.json()).then(r=>r.budget.limit_usd===amount)", arg=[endpoint, amount])
    page.evaluate("showProviderFailures('Codex · Fixture A')")
    page.wait_for_function("activeProviderReport?.report?.recent?.length && activeProviderReport.report.recent.every(row=>row.failed)")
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
    assert not errors, errors
    second.close()
    context.close()

