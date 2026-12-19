package main

const dashboardStyles = `
:root{
  color-scheme:light;
  --bg:var(--host-canvas,#f3f2ed); --surface:var(--host-panel,#fffefa);
  --surface-2:#f8f7f2; --surface-3:#edece5; --text:var(--host-text,#2d2a26);
  --muted:var(--host-muted,#68685f); --line:var(--host-line,#deddd4); --line-strong:#c2c2b7;
  --row:#fbfaf6; --hover:#eeefe7; --blue:#285b4b; --cyan:#67988d;
  --green:#367054; --orange:#a56528; --red:#ac4939; --violet:#736791;
  --selected:#e1eae0; --selected-text:#234c3b; --feature:#254d41; --feature-text:#f4f6e9;
  --shadow:0 4px 14px #302d2314; --focus:0 0 0 3px color-mix(in srgb,var(--green) 28%,transparent);
}
:root[data-host-theme="dark"]{
  color-scheme:dark;
  --bg:var(--host-canvas,#1d1b18); --surface:var(--host-panel,#24231f);
  --surface-2:#282722; --surface-3:#34332c; --text:var(--host-text,#f6f4f1);
  --muted:var(--host-muted,#b7b3a7); --line:var(--host-line,#413f37); --line-strong:#58574b;
  --row:#262520; --hover:#32342b; --blue:#a2cbb0; --cyan:#75a9ab; --green:#9ec89f;
  --orange:#dfa766; --red:#e79d89; --violet:#b5a6d3;
  --selected:#34473c; --selected-text:#c5dfc8; --feature:#294e41;
}
*{box-sizing:border-box}body{margin:0;background:var(--surface-2);color:var(--text);font:12px/1.38 Inter,ui-sans-serif,system-ui,-apple-system,Segoe UI,sans-serif}
main{max-width:1680px;margin:0 auto;padding:10px 10px 34px;--host-action-reserve:224px}.hero{display:flex;justify-content:space-between;gap:10px;align-items:center;background:color-mix(in srgb,var(--surface) 92%,var(--surface-3));border:1px solid var(--line-strong);border-radius:8px;padding:8px 10px;box-shadow:var(--shadow),inset 0 1px 0 rgba(255,255,255,.35);position:sticky;top:0;z-index:5;}
h1{font-size:17px;margin:0;font-weight:800;letter-spacing:0}.hint{color:var(--muted);font-size:11px}.controls{display:flex;gap:5px;align-items:center;flex-wrap:wrap;justify-content:flex-end}
input,select,button{height:28px;border:1px solid var(--line);background:var(--surface);color:var(--text);border-radius:6px;padding:0 8px;outline:none;transition:border-color .18s ease,background .18s ease,box-shadow .18s ease,filter .18s ease}input:focus-visible,select:focus-visible,button:focus-visible{box-shadow:var(--focus);border-color:var(--blue)}input[type="checkbox"]{appearance:auto;width:13px;height:13px;min-width:13px;margin:0;padding:0;border:0;border-radius:3px;background:transparent;vertical-align:-2px;accent-color:var(--blue)}input[type="checkbox"]:focus-visible{box-shadow:var(--focus);outline:none}button{background:var(--feature);border-color:var(--feature);color:var(--feature-text);cursor:pointer;font-weight:760}button:hover{filter:brightness(1.06)}button:disabled{opacity:.45;cursor:not-allowed}.ghost{background:var(--surface-2);color:var(--text);border-color:var(--line)}.danger-ghost{color:var(--red);border-color:color-mix(in srgb,var(--red) 34%,var(--line));background:color-mix(in srgb,var(--red) 6%,var(--surface-2))}
.modal-backdrop{position:fixed;inset:0;z-index:80;display:grid;place-items:center;padding:16px;background:rgba(2,6,23,.46);}.modal-backdrop[hidden]{display:none}.modal-panel{width:min(520px,100%);background:color-mix(in srgb,var(--surface) 92%,transparent);border:1px solid var(--line-strong);border-radius:8px;box-shadow:0 24px 70px rgba(0,0,0,.32);overflow:hidden;}.modal-head{display:flex;align-items:center;justify-content:space-between;gap:8px;padding:10px 12px;border-bottom:1px solid var(--line);background:var(--surface-2)}.modal-title-actions{display:flex;align-items:center;gap:8px;min-width:0;flex-wrap:wrap}.modal-head h2{margin:0;font-size:14px;font-weight:850;letter-spacing:0}.compact-danger{height:24px;padding:0 8px;font-size:10.5px}.icon-button{width:28px;min-width:28px;padding:0;font-size:18px;line-height:1}.modal-body{display:grid;gap:8px;padding:10px 12px}.form-row{display:grid;grid-template-columns:78px minmax(0,1fr);gap:8px;align-items:center}.form-row span{color:var(--muted);font-size:11px;font-weight:780}.form-row input{width:100%;height:30px}.modal-note{border:1px solid var(--line);border-radius:6px;background:color-mix(in srgb,var(--surface-2) 82%,transparent);padding:7px 8px;color:var(--muted);font-size:11px;line-height:1.45;min-width:0}.modal-note code{color:var(--text);font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.oauth-link-row{display:flex;align-items:center;gap:6px;min-width:0;flex-wrap:wrap}.oauth-open-link{display:inline-flex;align-items:center;justify-content:center;min-height:24px;border:1px solid color-mix(in srgb,var(--blue) 42%,var(--line));border-radius:6px;background:color-mix(in srgb,var(--blue) 8%,var(--surface));padding:0 8px;color:var(--blue);font-weight:820;text-decoration:none}.oauth-copy-link{height:24px;font-size:10.5px}.oauth-link-row code{max-width:260px;display:inline-block}.modal-status{min-height:20px;color:var(--muted);font-size:11px;line-height:1.45}.modal-status.ok{color:var(--green);font-weight:780}.modal-status.warn{color:var(--orange);font-weight:780}.modal-status.bad{color:var(--red);font-weight:780}.modal-progress-status{display:flex;align-items:center;justify-content:space-between;gap:8px}.modal-progress-status b{font-size:10.5px;font-variant-numeric:tabular-nums}.modal-progress{height:4px;margin-top:4px;border:1px solid var(--line);border-radius:999px;background:color-mix(in srgb,var(--surface-3) 55%,var(--surface));overflow:hidden}.modal-progress span{display:block;height:100%;min-width:2px;border-radius:999px;background:var(--surface-2);transition:width .28s ease}.modal-actions{display:flex;justify-content:flex-end;gap:6px;padding:10px 12px;border-top:1px solid var(--line);background:color-mix(in srgb,var(--surface-2) 86%,transparent);flex-wrap:wrap}
.auth-import-panel{width:min(860px,100%)}.auth-import-text-row{align-items:start}.auth-import-text-row textarea{width:100%;min-height:180px;max-height:38vh;resize:vertical;border:1px solid var(--line);border-radius:6px;background:var(--surface-2);color:var(--text);padding:7px 8px;font:11px/1.45 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace}.auth-import-overwrite{display:flex;align-items:center;gap:6px;color:var(--muted);font-size:11px;font-weight:760}.auth-import-overwrite input{height:auto}.auth-import-results{display:grid;gap:5px;max-height:260px;overflow:auto;padding-right:2px}.auth-import-result{display:grid;grid-template-columns:minmax(190px,1.2fr) minmax(220px,1fr);gap:5px 10px;border:1px solid var(--line);border-radius:6px;background:var(--surface-2);padding:6px 8px}.auth-import-result>div:first-child{min-width:0}.auth-import-result b,.auth-import-result span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.auth-import-result b{display:block;font-size:11.5px}.auth-import-result>div:first-child>span{display:block;color:var(--muted);font-size:10.5px}.auth-import-result-meta{display:flex;align-items:center;justify-content:flex-end;gap:4px;flex-wrap:wrap}.auth-import-warnings{grid-column:1 / -1;display:flex;gap:5px;flex-wrap:wrap}.auth-import-warning,.auth-import-error{color:var(--orange);font-size:10.5px}.auth-import-error{border:1px solid color-mix(in srgb,var(--red) 30%,var(--line));border-radius:5px;background:color-mix(in srgb,var(--red) 6%,var(--surface));padding:5px 7px;color:var(--red)}
.status{min-height:16px;margin:5px 2px;color:var(--muted);font-size:11px}.tabs{display:flex;gap:6px;margin:0 0 8px;align-items:center;flex-wrap:wrap}.tab-strip{display:flex;gap:6px;align-items:center;flex:1 1 auto;min-width:0;overflow:auto;scrollbar-width:thin}.tab{height:30px;background:var(--surface-2);color:var(--muted);border-color:var(--line);font-weight:760;white-space:nowrap}.tab.active{background:var(--blue);border-color:var(--blue);color:#fff}.tab-count{font-size:10px;margin-left:5px;opacity:.78}.provider-picker{position:relative;margin-left:auto}.picker-panel{display:none;position:absolute;right:0;top:34px;z-index:20;width:290px;max-height:360px;overflow:auto;background:var(--surface);border:1px solid var(--line-strong);border-radius:8px;box-shadow:var(--shadow);padding:6px}.provider-picker.open .picker-panel{display:block}.picker-row{display:grid;grid-template-columns:18px minmax(0,1fr) max-content;gap:7px;align-items:center;min-height:28px;padding:3px 4px;border-radius:6px;color:var(--text)}.picker-row:hover{background:var(--hover)}.picker-row input{height:auto}.picker-name{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;font-weight:730}.picker-meta{color:var(--muted);font-size:10.5px;font-variant-numeric:tabular-nums}.fallback-key{display:none}.fallback-key.on{display:inline-block}[data-page]{display:none}[data-page].page-on{display:block}.command-grid{display:grid;grid-template-columns:minmax(0,1.75fr) minmax(300px,.72fr);gap:6px}.cards{display:grid;grid-template-columns:repeat(5,minmax(0,1fr));gap:5px}.metric{background:var(--surface-2);border:1px solid color-mix(in srgb,var(--line) 80%,var(--accent,var(--blue)) 20%);border-radius:6px;padding:6px 8px;min-width:0;box-shadow:inset 0 1px 0 rgba(255,255,255,.28)}
.label{color:var(--muted);font-size:10.5px;white-space:nowrap}.label:before{content:"";display:inline-block;width:5px;height:5px;border-radius:2px;background:var(--accent,var(--cyan));margin-right:5px;vertical-align:1px}.value{font-size:17px;font-weight:800;margin:0;font-variant-numeric:tabular-nums;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.sub{font-size:10.5px;color:var(--muted);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.layout{display:grid;grid-template-columns:1.52fr .78fr;gap:6px;margin-top:6px}.section{background:var(--surface);border:1px solid var(--line);border-radius:7px;overflow:hidden;box-shadow:0 8px 22px rgba(15,23,42,.07)}.section h2{font-size:12px;margin:0;padding:6px 8px;border-bottom:1px solid var(--line);display:flex;justify-content:space-between;gap:8px;background:var(--surface-2)}.section-body{padding:6px 8px}.scroll{overflow:auto;scrollbar-color:var(--line-strong) transparent;scrollbar-width:thin}.insights{display:grid;grid-template-columns:1fr;gap:5px}.insight{border:1px solid var(--line);background:var(--surface-2);border-radius:6px;padding:5px 7px;min-width:0;display:grid;grid-template-columns:74px minmax(0,1fr);column-gap:7px;align-items:center}.insight b{display:block;font-size:12px;margin:0;font-variant-numeric:tabular-nums;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.insight span{display:block;color:var(--muted);font-size:10.5px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.insight span:first-child{grid-row:1 / 3;color:var(--text);font-weight:760}.tone-red{border-color:color-mix(in srgb,var(--red) 40%,var(--line));background:color-mix(in srgb,var(--red) 8%,var(--surface))}.tone-orange{border-color:color-mix(in srgb,var(--orange) 40%,var(--line));background:color-mix(in srgb,var(--orange) 8%,var(--surface))}.tone-green{border-color:color-mix(in srgb,var(--blue) 32%,var(--line));background:color-mix(in srgb,var(--blue) 6%,var(--surface))}
.chart{width:100%;height:184px;display:block}.trend-hit{fill:transparent;pointer-events:all;cursor:crosshair}.trend-guide{stroke:var(--line-strong);stroke-width:1.2;stroke-dasharray:4 4}.trend-dot{stroke:var(--surface);stroke-width:2}.trend-tip-box{fill:color-mix(in srgb,var(--surface) 94%,var(--surface-3));stroke:var(--line-strong);filter:drop-shadow(0 8px 16px rgba(15,23,42,.14))}.trend-tip-title{fill:var(--text);font-size:12px;font-weight:800}.trend-tip-line{fill:var(--muted);font-size:11px}.legend{display:flex;gap:12px;align-items:center;justify-content:center;color:var(--muted);font-size:10.5px;margin-top:1px}.dot{width:7px;height:7px;border-radius:50%;display:inline-block;margin-right:4px}.mix{display:grid;gap:5px}.mix-row{display:grid;grid-template-columns:72px 1fr 68px;gap:7px;align-items:center;font-size:11px}.bar{height:7px;min-width:68px;background:color-mix(in srgb,var(--surface-3) 48%,var(--surface));border:1px solid var(--line);border-radius:999px;overflow:hidden}.bar span{display:block;min-width:2px;height:100%;background:var(--color,var(--blue));border-radius:999px}.cell-meter{display:grid;gap:2px;min-width:108px}.cell-meter b{font-size:11.5px;font-weight:760}.cell-meter .bar{height:5px}.pill{font-size:10.5px;border:1px solid var(--line);border-radius:999px;padding:1px 6px;color:var(--muted);white-space:nowrap;background:var(--surface-2)}.pill.tier-free{color:var(--blue);border-color:color-mix(in srgb,var(--blue) 38%,var(--line));background:color-mix(in srgb,var(--blue) 7%,var(--surface))}.pill.tier-super{color:var(--violet);border-color:color-mix(in srgb,var(--violet) 42%,var(--line));background:color-mix(in srgb,var(--violet) 9%,var(--surface))}.pill.tier-heavy{color:var(--orange);border-color:color-mix(in srgb,var(--orange) 44%,var(--line));background:color-mix(in srgb,var(--orange) 9%,var(--surface))}.quota-compact{display:grid;grid-template-columns:28px minmax(88px,1fr) minmax(126px,max-content);gap:5px;align-items:center;min-width:248px;font-size:10.5px;color:var(--muted);text-align:left}.quota-compact+.quota-compact{margin-top:3px}.quota-compact .bar{height:6px}.danger{color:var(--red);font-weight:740}.warn{color:var(--orange);font-weight:740}.ok{color:var(--blue);font-weight:740}
.account-toolbar{display:grid;grid-template-columns:minmax(220px,300px) 128px max-content minmax(12px,1fr) 86px 62px 54px 62px;gap:5px;align-items:center;margin-bottom:6px}.account-toolbar>input{min-width:0;width:100%}.account-toolbar select,.account-toolbar button{width:100%}.account-toolbar .spacer{display:block}.column-controls{display:flex;gap:4px;align-items:center;flex-wrap:nowrap;min-width:max-content}.column-controls label{display:inline-flex;align-items:center;gap:4px;height:24px;border:1px solid var(--line);border-radius:6px;background:color-mix(in srgb,var(--surface-2) 88%,transparent);padding:0 6px;color:var(--muted);font-size:10.5px;font-weight:760;white-space:nowrap}.column-controls label:hover{border-color:var(--line-strong);color:var(--text);background:var(--hover)}.column-controls input{flex:0 0 auto}.hide-account-perf [data-col="perf"],.hide-account-cache [data-col="cache"],.hide-account-quota5h [data-col="quota5h"],.hide-account-status [data-col="status"]{display:none}.page-label{min-width:54px;text-align:center;color:var(--muted);font-size:11px;font-weight:750}.account-summary-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(96px,1fr));gap:5px;margin-bottom:6px}.account-summary-card{border:1px solid var(--line);border-radius:6px;background:var(--surface-2);padding:5px 7px;min-width:0;text-align:left}.account-summary-card span{display:block;color:var(--muted);font-size:10.5px}.account-summary-card b{display:block;margin-top:0;font-size:13px;font-variant-numeric:tabular-nums;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.account-summary-action{height:auto;color:var(--text);font:inherit;box-shadow:none;cursor:pointer;position:relative;overflow:hidden;transition:border-color .18s ease,background .18s ease,box-shadow .18s ease,transform .18s ease}.account-summary-action:after{content:"";position:absolute;inset:0;background:var(--surface-2);opacity:.42;pointer-events:none}.account-summary-action:hover{transform:translateY(-1px);box-shadow:0 8px 18px rgba(15,23,42,.11)}.account-summary-action small{display:block;margin-top:1px;color:var(--muted);font-size:10px;font-weight:780}.invalid-auth-action,.workspace-deactivated-action,.autoban-release-action{background:color-mix(in srgb,var(--surface-2) 72%,transparent);border-color:color-mix(in srgb,var(--line) 74%,var(--blue) 26%);}.invalid-auth-action.has-invalid{background:var(--surface-2);border-color:color-mix(in srgb,var(--red) 56%,var(--line));box-shadow:inset 0 1px 0 rgba(255,255,255,.18),0 7px 20px color-mix(in srgb,var(--red) 16%,transparent)}.workspace-deactivated-action.has-invalid{background:var(--surface-2);border-color:color-mix(in srgb,var(--orange) 58%,var(--line));box-shadow:inset 0 1px 0 rgba(255,255,255,.18),0 7px 20px color-mix(in srgb,var(--orange) 16%,transparent)}.autoban-release-action.has-invalid{background:var(--surface-2);border-color:color-mix(in srgb,var(--red) 58%,var(--line));box-shadow:inset 0 1px 0 rgba(255,255,255,.18),0 7px 20px color-mix(in srgb,var(--red) 16%,transparent)}.invalid-auth-action.has-invalid span,.invalid-auth-action.has-invalid small,.autoban-release-action.has-invalid span,.autoban-release-action.has-invalid small{color:color-mix(in srgb,var(--red) 76%,var(--text))}.workspace-deactivated-action.has-invalid span,.workspace-deactivated-action.has-invalid small{color:color-mix(in srgb,var(--orange) 76%,var(--text))}.invalid-auth-action.has-invalid b,.autoban-release-action.has-invalid b{color:var(--red)}.workspace-deactivated-action.has-invalid b{color:var(--orange)}.invalid-auth-panel{width:min(760px,100%)}.workspace-deactivated-panel{width:min(720px,100%)}.autoban-release-panel{width:min(760px,100%)}.invalid-auth-toolbar{display:flex;align-items:center;justify-content:space-between;gap:8px}.invalid-auth-toolbar span{color:var(--muted);font-size:11px;font-weight:780}.invalid-auth-list{display:grid;gap:5px;max-height:420px;overflow:auto;padding-right:2px;scrollbar-width:thin}.invalid-auth-row{display:grid;grid-template-columns:24px minmax(170px,1.15fr) minmax(128px,.78fr) minmax(120px,.8fr) 78px 60px;gap:6px;align-items:center;border:1px solid var(--line);border-radius:6px;background:color-mix(in srgb,var(--surface-2) 82%,transparent);padding:5px 6px;min-width:0}.workspace-deactivated-row{grid-template-columns:24px minmax(170px,1.15fr) minmax(128px,.78fr) minmax(120px,.8fr) 60px}.autoban-release-row{grid-template-columns:24px minmax(170px,1.1fr) minmax(128px,.78fr) minmax(160px,.95fr) 68px}.invalid-auth-row:hover{background:color-mix(in srgb,var(--red) 5%,var(--surface-2));border-color:color-mix(in srgb,var(--red) 24%,var(--line))}.workspace-deactivated-row:hover{background:color-mix(in srgb,var(--orange) 6%,var(--surface-2));border-color:color-mix(in srgb,var(--orange) 28%,var(--line))}.autoban-release-row:hover{background:color-mix(in srgb,var(--red) 6%,var(--surface-2));border-color:color-mix(in srgb,var(--red) 28%,var(--line))}.invalid-auth-row.busy{border-color:color-mix(in srgb,var(--blue) 42%,var(--line));box-shadow:inset 3px 0 0 var(--blue)}.invalid-auth-check{display:flex;align-items:center;justify-content:center}.invalid-auth-main,.invalid-auth-meta{display:grid;gap:1px;min-width:0}.invalid-auth-main b,.invalid-auth-main span,.invalid-auth-meta span,.invalid-auth-reason,.invalid-auth-reason b,.invalid-auth-reason span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.invalid-auth-main b{font-size:11.5px;color:var(--text)}.invalid-auth-main span,.invalid-auth-meta span,.invalid-auth-reason{font-size:10.5px;color:var(--muted)}.invalid-auth-reason{color:var(--red);font-weight:760}.invalid-auth-reason b{display:block;color:var(--red);font-size:11px}.invalid-auth-reason span{display:block;color:var(--muted);font-size:10.5px;font-weight:650}.workspace-deactivated-row .invalid-auth-reason{color:var(--orange)}.workspace-deactivated-row .invalid-auth-reason b{color:var(--orange)}.invalid-auth-pager{display:flex;align-items:center;justify-content:flex-end;gap:6px}.invalid-auth-empty{border:1px dashed var(--line-strong);border-radius:6px;padding:14px;color:var(--muted);text-align:center}.autoban-toolbar{display:grid;grid-template-columns:minmax(180px,1fr) 86px 62px 54px 62px;gap:5px;align-items:center;margin-bottom:6px}.autoban-toolbar select,.autoban-toolbar button{width:100%}.autoban-scope{color:var(--muted);font-size:11px;font-weight:740;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.account-table-wrap{max-height:700px;border:1px solid var(--line);border-radius:6px;background:var(--surface)}.autoban-table-wrap{max-height:310px;border:1px solid var(--line);border-radius:6px;background:var(--surface)}.model-table-wrap{max-height:230px}.recent-table-wrap{max-height:360px}.account-table th,.account-table td{padding:5px 7px}.account-cell{min-width:230px;max-width:360px}.account-name{display:block;color:var(--text);font-weight:800;line-height:1.22;overflow-wrap:anywhere;white-space:normal}.account-meta{display:flex;gap:4px;align-items:center;flex-wrap:wrap;margin-top:3px}.account-id{color:var(--muted);font-size:10.5px;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;overflow-wrap:anywhere;white-space:normal}.metric-stack{display:grid;gap:1px;font-variant-numeric:tabular-nums}.metric-stack b{font-size:11.5px}.metric-stack span{color:var(--muted);font-size:10.5px}.metric-stack .cost-line{color:var(--blue);font-weight:760}.cost-weak{color:var(--muted);font-size:10.5px}.recent-model{min-width:210px;max-width:360px}.recent-primary{display:flex;gap:5px;align-items:center;min-width:0}.model-chip{display:inline-flex;align-items:center;max-width:230px;min-height:22px;border:1px solid var(--line);border-radius:999px;background:var(--surface-2);padding:1px 8px;color:var(--text);font-weight:850;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.model-chip:before{content:"";width:7px;height:7px;border-radius:50%;background:var(--blue);box-shadow:0 0 0 3px color-mix(in srgb,var(--blue) 12%,transparent);margin-right:6px;flex:0 0 auto}.recent-sub{display:block;margin-top:3px;color:var(--muted);font-size:10.5px;max-width:340px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.recent-badges{display:flex;gap:5px;align-items:center;justify-content:flex-start;flex-wrap:wrap}.latency-pill,.cost-pill{display:inline-flex;align-items:center;justify-content:center;min-height:22px;border:1px solid var(--line);border-radius:999px;background:var(--surface-2);padding:1px 8px;font-weight:850;font-variant-numeric:tabular-nums;color:var(--text)}.latency-pill.fast{color:var(--blue);border-color:color-mix(in srgb,var(--blue) 30%,var(--line));background:color-mix(in srgb,var(--blue) 7%,var(--surface))}.latency-pill.slow{color:var(--orange);border-color:color-mix(in srgb,var(--orange) 35%,var(--line));background:color-mix(in srgb,var(--orange) 8%,var(--surface))}.cost-pill{background:color-mix(in srgb,var(--text) 5%,var(--surface));border-color:var(--line-strong)}.token-main{font-weight:850;font-variant-numeric:tabular-nums}.token-sub,.detail-sub{display:block;margin-top:2px;color:var(--muted);font-size:10.5px;font-variant-numeric:tabular-nums}.detail-main{font-weight:780;color:var(--text)}.status-pill{display:inline-flex;align-items:center;justify-content:center;min-height:20px;border:1px solid var(--line);border-radius:999px;padding:0 7px;background:var(--surface-2);font-size:10.5px;font-weight:800}.status-pill.danger{border-color:color-mix(in srgb,var(--red) 40%,var(--line));background:color-mix(in srgb,var(--red) 8%,var(--surface))}.status-pill.warn{border-color:color-mix(in srgb,var(--orange) 40%,var(--line));background:color-mix(in srgb,var(--orange) 8%,var(--surface))}.status-pill.ok{border-color:color-mix(in srgb,var(--blue) 28%,var(--line));background:color-mix(in srgb,var(--blue) 6%,var(--surface))}
table{width:100%;border-collapse:collapse}th,td{padding:5px 7px;border-bottom:1px solid var(--line);text-align:left;white-space:nowrap}th{font-size:10.5px;color:var(--muted);font-weight:720;background:var(--surface-3);position:sticky;top:0;z-index:1;text-transform:none}tbody tr:nth-child(even) td{background:var(--row)}tr:hover td{background:var(--hover)}td.num{text-align:right;font-variant-numeric:tabular-nums}.bad{color:var(--red);font-weight:740}.muted{color:var(--muted)}.mini{font-size:10.5px;color:var(--muted);overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
@media(max-width:1180px){.command-grid,.layout{grid-template-columns:1fr}.cards{grid-template-columns:repeat(3,1fr)}.account-toolbar{grid-template-columns:minmax(220px,1fr) 128px max-content 86px 62px 54px 62px}.account-toolbar .spacer{display:none}.account-summary-grid{grid-template-columns:repeat(2,minmax(0,1fr))}.invalid-auth-row{grid-template-columns:24px minmax(180px,1fr) 78px 60px}.invalid-auth-meta,.invalid-auth-reason{grid-column:2 / -1}}@media(max-width:720px){main{padding:7px 7px 28px}.hero{display:block;padding:8px 10px}.controls{justify-content:flex-start;margin-top:7px}.cards{grid-template-columns:repeat(2,minmax(0,1fr))}.value{font-size:15px}.form-row{grid-template-columns:1fr}.account-toolbar,.autoban-toolbar{grid-template-columns:1fr 1fr;align-items:center}.account-toolbar>input{grid-column:1 / -1;min-width:0;width:100%}.autoban-scope,.column-controls{grid-column:1 / -1}.column-controls{overflow:auto;padding-bottom:1px}.account-summary-grid{grid-template-columns:1fr}.account-table-wrap{max-height:540px}.autoban-table-wrap{max-height:300px}.invalid-auth-panel{width:min(100%,calc(100vw - 14px))}.invalid-auth-list{max-height:56vh}.invalid-auth-row{grid-template-columns:24px minmax(0,1fr) 1fr 1fr}.invalid-auth-row button{width:100%}.invalid-auth-main{grid-column:2 / -1}.invalid-auth-meta,.invalid-auth-reason{grid-column:2 / -1}.insight{grid-template-columns:1fr}.insight span:first-child{grid-row:auto}.quota-compact{grid-template-columns:28px 1fr 92px;min-width:224px}th,td{padding:5px 6px}}
.log-export-panel{width:min(760px,100%)}.log-export-grid{grid-template-columns:1fr 1fr}.log-export-grid .modal-status{grid-column:1 / -1}.key-summary-table-wrap{max-height:260px}
.invalid-auth-row:not(.workspace-deactivated-row):not(.autoban-release-row){grid-template-columns:24px minmax(170px,1.15fr) minmax(128px,.78fr) minmax(120px,.8fr) 82px 104px}.invalid-auth-row.is-legacy{opacity:.72}.invalid-auth-row.is-runtime{box-shadow:inset 3px 0 0 color-mix(in srgb,var(--orange) 72%,var(--line))}@media(max-width:1180px){.invalid-auth-row:not(.workspace-deactivated-row):not(.autoban-release-row){grid-template-columns:24px minmax(180px,1fr) 82px 104px}}@media(max-width:720px){.invalid-auth-row:not(.workspace-deactivated-row):not(.autoban-release-row){grid-template-columns:24px minmax(0,1fr) 1fr 1fr}}
.quota-activation-panel{width:min(1120px,100%)}.quota-activation-force,.quota-activation-ack{display:flex;align-items:center;gap:7px;color:var(--muted);font-size:11px;font-weight:760}.quota-activation-force:has(input:checked){color:var(--red)}.quota-activation-summary{color:var(--muted);font-size:11px;font-weight:760}.quota-activation-table-wrap{max-height:48vh;overflow:auto;border:1px solid var(--line);border-radius:6px}.quota-activation-table-wrap td{vertical-align:top}.quota-activation-account{display:grid;min-width:180px}.quota-activation-account small{color:var(--muted);font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace}.quota-activation-window{display:grid;gap:1px;min-width:104px}.quota-activation-window small{color:var(--muted)}.quota-activation-transition{display:flex;align-items:center;gap:6px;min-width:228px}.quota-activation-pagination{display:flex;align-items:center;justify-content:flex-end;gap:8px;color:var(--muted);font-size:11px;font-weight:760}.quota-activation-reason{white-space:normal;min-width:150px}.quota-activation-force-warning{color:var(--red);font-weight:800}


/* Navigation and workspace */
body{background:var(--bg);font-size:13px;line-height:1.5}
.workspace{display:grid;grid-template-columns:218px minmax(0,1fr);min-height:100vh}
.rail{background:var(--surface);border-right:1px solid var(--line);position:sticky;top:0;height:100dvh;display:flex;flex-direction:column;min-width:0;z-index:8}
.brand{height:78px;display:flex;align-items:center;gap:10px;padding:0 20px;border-bottom:1px solid var(--line);font-size:16px;letter-spacing:-.45px;flex-shrink:0}
.brand-mark{display:block;position:relative;width:30px;height:30px;border-radius:8px;background:var(--feature)}
.brand-mark:before{content:"";position:absolute;bottom:8px;left:7px;width:4px;height:7px;border-radius:1px;background:#b5d7bf;box-shadow:6px -4px #c2ddc4,12px -8px #eff3d8}
.rail-body{overflow:auto;scrollbar-width:thin;padding:20px 12px;flex:1}
.rail-label{display:block;font-size:11px;font-weight:650;letter-spacing:.06em;color:var(--muted);margin:0 9px 8px}
.rail .tabs,.rail .tab-strip,.rail-tools{display:flex;flex-direction:column;align-items:stretch;overflow:visible;gap:3px}
.rail .tabs{margin:0}
.tab-strip .rail-label,.tools-label{margin-top:22px}
.rail .tab,.rail-tools button{display:flex;align-items:center;gap:9px;text-align:left;min-width:0;width:100%;height:auto;min-height:36px;padding:7px 10px;border:0;border-radius:6px;background:transparent;color:var(--text);font-weight:550;font-size:12px;white-space:normal;overflow-wrap:anywhere}
.rail .tab[hidden]{display:none}
.rail .tab:before{content:"";width:8px;height:8px;border-radius:2px;border:1.5px solid currentColor;flex-shrink:0}
.rail .tab[data-provider]:before{width:6px;height:6px;border-radius:50%;margin-inline:1px}
.rail .tab.active{box-shadow:inset 2px 0 var(--blue);background:var(--selected);color:var(--selected-text);font-weight:750}
.rail .tab:hover,.rail-tools button:hover,.rail-footer button:hover{background:var(--hover)}
.tab-count{margin-left:auto;font-size:10px;font-weight:550;font-variant-numeric:tabular-nums;opacity:.8}
.rail .provider-picker{margin:5px 0 0;position:static}
#provider-picker-button{width:100%;height:30px;font-size:11px;border-style:dashed;color:var(--muted);background:transparent}
.rail .picker-panel{position:static;width:100%;margin:6px 0;box-shadow:none}
.rail-tools button:before{content:"";width:10px;height:10px;flex:none;background:currentColor;opacity:.7;clip-path:polygon(40% 0,60% 0,60% 40%,100% 40%,100% 60%,60% 60%,60% 100%,40% 100%,40% 60%,0 60%,0 40%,40% 40%)}
.rail-footer{border-top:1px solid var(--line);display:flex;gap:6px;align-items:center;justify-content:space-between;padding:14px}
.rail-footer button,.rail-footer select{font-size:11px}
main{margin:0 auto;padding:24px clamp(16px,2.2vw,38px) 44px;width:100%;max-width:1620px;min-width:0}
.hero{box-shadow:none;background:transparent;border:0;border-radius:0;position:static;padding:0;display:flex;gap:12px;align-items:center;justify-content:space-between}
.page-heading{display:flex;align-items:center;gap:10px;min-width:0}
h1{font-size:clamp(23px,2.2vw,34px);font-weight:700;line-height:1.2;letter-spacing:-.04em;overflow-wrap:anywhere}
.controls{gap:7px}
input,select,button{font:inherit;font-size:12px;height:32px;border-radius:7px;transition:none}
button{font-weight:620;transition:none}
button:hover{filter:none}
.ghost,select{background:var(--surface)}
button:focus-visible,select:focus-visible,input:focus-visible,summary:focus-visible{outline:2px solid var(--green);outline-offset:2px}
#refresh{min-width:64px;background:var(--feature);color:var(--feature-text)}
#nav-toggle{display:none}
.status{margin:6px 0 18px;line-height:1.5;font-size:12px}
.login-strip{display:none}
.login-strip:has(.fallback-key.on){display:flex;align-items:center;gap:10px;flex-wrap:wrap;padding:12px 14px;background:var(--surface);border:1px solid var(--line);border-radius:9px;margin-bottom:12px}
.login-strip label{display:flex;align-items:center;gap:6px}
.login-strip .muted{font-size:11px}
/* Metric hierarchy and data surfaces */
.section,.metric{min-width:0;border-radius:11px;background:var(--surface);border:1px solid var(--line);box-shadow:none}
.section{margin-bottom:10px}
.section h2,.section>summary{padding:13px 16px;background:transparent;font-size:14px;font-weight:680;align-items:center;color:var(--text)}
.section>summary{cursor:pointer}
.section-body{padding:13px 16px}
.mini,.sub,.legend,.mix-row,.label{font-size:11px}.mini{font-weight:500}
.headline-metrics{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:10px;margin:0 0 12px}
.headline-metrics .metric{padding:13px 15px}
.headline-metrics .label{font-size:12px}
.headline-metrics .value{font-size:clamp(21px,2.2vw,36px);letter-spacing:-.045em;font-weight:650;margin:5px 0}
.headline-metrics .metric:first-child{background:var(--feature);border-color:var(--feature);color:var(--feature-text)}
.headline-metrics .metric:first-child :is(.label,.sub){color:#d0e2d2}
.headline-metrics .metric:first-child .label:before{background:#acd5b7}
.label:before{width:6px;height:6px;border-radius:50%;margin-right:7px;box-shadow:none}
.cards{gap:8px}.cards .metric{background:var(--surface-2);padding:9px 11px}
.value{font-size:20px;letter-spacing:-.03em}
.layout,.command-grid{gap:12px;grid-template-columns:minmax(0,1.7fr) minmax(230px,.9fr);margin:0}
.secondary-panels{display:flex;flex-direction:column}
.secondary-panels .insights{grid-template-columns:repeat(auto-fit,minmax(165px,1fr))}
.insight{display:block;padding:9px 11px;border-radius:7px}
.insight b{font-size:15px;margin:3px 0}
.chart{height:206px}
.mix{gap:15px;padding:7px 0}
.mix-row{grid-template-columns:75px minmax(42px,1fr) auto}
.mix-row .bar{min-width:0}
.section h3{font-size:13px}
thead th{background:var(--surface-2);padding:9px 10px}
td,.account-table td{padding:8px 10px}
.account-table td{padding:5px 8px;line-height:1.24;font-variant-numeric:tabular-nums}
.account-table .metric-stack{gap:1px}
.account-identity{min-width:145px;max-width:225px}
.account-identity summary{cursor:pointer;display:flex;align-items:center;gap:6px;list-style:none;min-height:28px}
.account-identity summary::-webkit-details-marker{display:none}
.account-identity summary::before{content:"";width:5px;height:5px;flex:none;border:solid var(--muted);border-width:1.5px 1.5px 0 0;transform:rotate(45deg)}
.account-identity[open] summary::before{transform:rotate(135deg)}
.account-identity .account-name{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.account-identity[open] .account-name{white-space:normal;overflow-wrap:anywhere}
.account-tier{font-size:10px;border:1px solid var(--line);border-radius:5px;color:var(--selected-text);padding:1px 5px}
.account-identity .account-id{width:100%}
.account-table tbody tr:focus-within td{background:var(--hover)}
.model-price{font-variant-numeric:tabular-nums}
.account-summary-grid{grid-template-columns:repeat(auto-fit,minmax(96px,1fr))}
.account-summary-card{border-radius:7px}
.account-summary-action:after{display:none}
.modal-backdrop{background:#181c1a66}
.modal-panel{background:var(--surface);border-radius:12px;max-height:92dvh;overflow:auto;box-shadow:var(--shadow)}
.modal-head,.modal-body,.modal-actions{padding:14px 16px}
.modal-head,.modal-actions{background:var(--surface-2)}
.scroll{max-width:100%}
@media(max-width:1100px){
  .workspace{grid-template-columns:184px minmax(0,1fr)}
  .brand{padding:0 13px;font-size:14px}
  .account-toolbar{display:flex;flex-wrap:wrap}.account-toolbar>input{min-width:0}
  .layout,.command-grid{grid-template-columns:minmax(0,1.45fr) minmax(210px,1fr)}
}
@media(max-width:840px){
  .workspace{display:block}
  main{padding:16px 12px 36px}
  .rail{display:none;position:static;height:auto;border:0;border-bottom:1px solid var(--line)}
  .nav-open .rail{display:flex}
  .rail-body{max-height:46dvh;padding:12px}.brand{height:44px}
  .rail-footer{padding:8px 12px}
  #nav-toggle{display:inline-block}
  .hero{flex-wrap:wrap}.controls{margin:0;justify-content:flex-start}
  .layout,.command-grid{grid-template-columns:minmax(0,1fr)}
  .headline-metrics{grid-template-columns:repeat(2,minmax(0,1fr));gap:8px}
  .headline-metrics .metric{padding:12px}
  .headline-metrics .value{font-size:25px}
  .section .mini{white-space:normal;text-align:right}
  .cards{grid-template-columns:repeat(2,minmax(0,1fr))}
  .status{margin-bottom:12px}.account-summary-grid{grid-template-columns:repeat(2,minmax(0,1fr))}
  .chart{height:170px}
  .modal-body{overflow-x:auto}.log-export-grid{grid-template-columns:1fr}
}

.home-section{margin:18px 0 23px}
.home-section h2{display:flex;align-items:center;gap:9px;margin:0 0 12px;color:var(--text);font-size:16px;letter-spacing:.01em}
.home-section h2 small{color:var(--muted);font:500 13px system-ui}
.module-family + .module-family{margin-top:14px}
.module-family h3{display:flex;align-items:center;gap:10px;margin:0 0 8px;font-size:13px;font-weight:650;color:var(--muted)}
.module-family h3::before{content:"";width:5px;height:12px;border-radius:2px;background:var(--module-accent,var(--blue))}
.module-family h3::after{content:"";height:1px;flex:1;background:var(--line)}
.module-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(min(100%,240px),1fr));gap:10px}
.module-family{--module-accent:var(--blue)}
.module-card{position:relative;display:flex;flex-direction:column;min-width:0;gap:10px;background:linear-gradient(125deg,color-mix(in srgb,var(--module-accent) 4%,var(--surface)),var(--surface) 70%);border:1px solid var(--line);border-radius:11px;padding:13px 15px;box-shadow:0 1px 2px #151b1808;color:var(--text)}
#home-endpoints .module-family{--module-accent:var(--cyan)}
#home-endpoints .module-family[data-family="OpenAI 兼容"]{--module-accent:var(--violet)}
.module-card:hover,.module-card:focus-within{border-color:var(--module-accent);box-shadow:0 3px 10px #18201912}
.module-heading{display:flex;gap:10px;align-items:center;min-width:0}
.module-mark{position:relative;display:grid;place-items:center;width:32px;height:32px;flex:none;background:color-mix(in srgb,var(--module-accent) 10%,var(--surface));border-radius:8px;color:var(--module-accent);font-size:17px}
.module-mark:before,.module-mark:after{content:"";position:absolute;box-sizing:border-box}
#home-pools .module-mark:before,#home-pools .module-mark:after{width:14px;height:10px;border:1.5px solid currentColor;border-radius:3px}
#home-pools .module-mark:before{transform:translate(-2px,-2px)}
#home-pools .module-mark:after{transform:translate(2px,2px);background:var(--surface)}
#home-endpoints .module-mark:before,#home-endpoints .module-mark:after{width:12px;height:8px;border:1.5px solid currentColor;border-radius:6px}
#home-endpoints .module-mark:before{transform:translate(-3px,2px) rotate(-40deg)}
#home-endpoints .module-mark:after{transform:translate(3px,-2px) rotate(-40deg)}
.module-link{line-height:1.35;font-family:inherit;font-size:15px;font-weight:650;color:inherit;text-decoration:none;overflow-wrap:anywhere}
.module-link:after{content:"";position:absolute;inset:0;border-radius:12px}
.module-link:focus-visible:after{outline:2px solid var(--blue);outline-offset:2px}
.module-arrow{margin-left:auto;color:var(--muted);font-size:16px}
.module-foot time{font-variant-numeric:tabular-nums;margin-left:auto}
.module-value{display:flex;align-items:baseline;gap:7px;font-variant-numeric:tabular-nums}
.module-value strong{font-size:28px;letter-spacing:-.045em;line-height:1.1}
.module-value span,.module-foot{color:var(--muted);font-size:12px}
.module-foot{display:flex;align-items:center;flex-wrap:wrap;gap:6px 12px;min-height:20px}
.module-state{position:relative;color:var(--blue);text-underline-offset:3px}
.module-state.issue{color:var(--red)}
#home-empty{margin:28px 0;padding:22px;background:var(--surface);border:1px dashed var(--line-strong);border-radius:12px}
.history-pools{display:flex;gap:8px;margin-bottom:12px;flex-wrap:wrap}
#module-nav:empty,.login-strip:not(:has(.fallback-key.on)){display:none}
[hidden]{display:none!important}
@media(max-width:580px){.module-grid{grid-template-columns:1fr}.home-section{margin:16px 0 22px}.module-card{gap:9px}.module-value strong{font-size:25px}}

.title-block{display:grid;gap:4px;min-width:0}.title-block .status{margin:0;max-width:74ch;font-size:11px;color:var(--muted)}
.hero{padding-bottom:16px;border-bottom:1px solid var(--line);align-items:center}
/* CPA places its own fixed actions over the right edge of the plugin iframe. */
.embedded .hero{padding-inline-end:max(0px,calc(var(--host-action-reserve) - clamp(12px,2.2vw,38px)));flex-wrap:wrap}
@media(max-width:640px){.embedded .hero{padding-inline-end:0;padding-top:52px}.embedded .hero .controls{justify-content:flex-start}}
.home-section{margin-block:22px 28px}.home-section h2{font-size:18px;letter-spacing:-.025em}
.home-section h2 small{padding:1px 7px;background:var(--surface-3);border-radius:5px;font-variant-numeric:tabular-nums}
.module-family{border:1px solid var(--line);border-radius:14px;background:var(--surface);overflow:hidden;box-shadow:0 2px 5px #16271f08}
.module-family h3{padding:9px 15px;margin:0;color:var(--text);font-size:13px;letter-spacing:.015em;background:color-mix(in srgb,var(--module-accent) 6%,var(--surface));border-bottom:1px solid var(--line)}
.module-family h3::before,.module-family h3::after{display:none}
.module-family .module-mark{height:23px;width:23px;background:transparent}
.module-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,202px),1fr));gap:1px;background:var(--line)}
.module-card{border:0;border-radius:0;background:var(--surface);box-shadow:none;padding:16px 18px;gap:12px}
.module-card:hover,.module-card:focus-within{box-shadow:none;background:color-mix(in srgb,var(--blue) 5%,var(--surface))}
.module-link:after{border-radius:0}.module-link:focus-visible:after{outline-offset:-3px}
.module-value strong{font-size:clamp(26px,2vw,34px);font-weight:600}.module-foot{align-items:baseline;gap:4px 9px}
.module-foot time{margin-left:0}.module-arrow{color:var(--blue)}
#home-pools .module-family{width:min(100%,325px)}#home-pools .module-foot:empty{display:none}
.model-name{display:grid;gap:2px}.model-name small{color:var(--muted);font-size:11px}
.rate-link{height:auto;padding:4px 6px;border:0;background:transparent;color:var(--blue);font-size:12px;text-align:left;font-variant-numeric:tabular-nums;text-decoration:underline;text-decoration-color:color-mix(in srgb,currentColor 35%,transparent);text-underline-offset:4px}
.pending-details summary{padding:12px 16px;cursor:pointer;font-weight:600}.pending-details ul{padding-inline-start:1.2em}.pending-details li{margin-block:.5em;overflow-wrap:anywhere}
#rate-panel [hidden]{display:none!important}#rate-panel .rate-amounts small{display:block;font-size:12px;color:var(--muted)}
#rate-panel{position:fixed;inset:0 0 0 auto;margin:0;width:min(450px,100%);height:100dvh;max-width:100%;max-height:100dvh;color:var(--text);background:var(--surface);border:0;border-left:1px solid var(--line);padding:clamp(18px,3vw,32px);box-shadow:-10px 0 50px #101d1917;overflow:auto}
#rate-panel::backdrop{background:#141c1955}#rate-panel header{display:flex;justify-content:space-between;align-items:flex-start;gap:10px;padding-bottom:18px;border-bottom:1px solid var(--line)}
#rate-panel h2{margin:5px 0 0;overflow-wrap:anywhere;font-size:24px;line-height:1.2;letter-spacing:-.035em}#rate-panel header small,#rate-panel dt,#rate-panel time{color:var(--muted)}
#rate-panel h3{margin:21px 0 10px;font-size:14px}#rate-close{flex:none;width:32px;height:32px;font-size:20px}
.rate-amounts,.rate-fields{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}
.rate-amounts>div{background:var(--surface-2);border:1px solid var(--line);border-radius:8px;padding:11px}
#rate-panel dd{margin:2px 0;font-variant-numeric:tabular-nums}.rate-amounts dd{font-size:20px}.rate-meta>div,#rate-panel li{display:flex;justify-content:space-between;gap:8px;padding:7px 0;border-bottom:1px solid var(--line)}.rate-meta dd{text-align:right;overflow-wrap:anywhere}
#rate-panel ul{padding:0}#rate-panel li{flex-wrap:wrap}#rate-panel form label{display:grid;gap:4px;margin:8px 0;color:var(--muted)}#rate-panel form input,#rate-panel form select{width:100%}#rate-message{color:var(--blue)}
@media(max-width:580px){.module-grid{grid-template-columns:1fr}.hero{align-items:flex-start}.module-card{padding:13px 16px;gap:7px}.module-foot time{margin-left:auto}#home-pools .module-family,#rate-panel{width:100%}}
.native-cooldown{display:flex;justify-content:space-between;gap:14px;align-items:center;border-bottom:1px solid var(--line);padding:12px 8px;line-height:1.5}
.native-cooldown>div{min-width:0;overflow-wrap:anywhere}
.native-cooldown>div:last-child{text-align:right;font-variant-numeric:tabular-nums;flex-shrink:0}
.native-cooldown span{display:block;color:var(--muted);font-size:12px}
.native-cooldown [data-retry-at]{color:var(--accent)}
#autoban-release-modal button[hidden]{display:none}
@media(max-width:500px){.native-cooldown{display:block}.native-cooldown>div:last-child{display:flex;align-items:center;text-align:left;flex-wrap:wrap;gap:8px;margin-top:6px}}
`
