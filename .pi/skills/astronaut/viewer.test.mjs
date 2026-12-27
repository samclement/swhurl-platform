// Optional browser regression. No driver or npm install; don't disable the browser sandbox.
import test from 'node:test';
import assert from 'node:assert/strict';
import {mkdtempSync, readFileSync, rmSync, writeFileSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {spawnSync} from 'node:child_process';
import {render} from './render.mjs';

const read=name=>JSON.parse(readFileSync(new URL(name,import.meta.url)));
const browser=process.env.CHROMIUM || 'chromium';
const missing=spawnSync(browser,['--version']).error?.code==='ENOENT';

test('camera and implementation selection survive navigation and shared focus',{
  skip:missing && 'Set CHROMIUM to a Chromium executable to exercise the viewer'
},()=>{
  const html=render(read('system.json'),true,read('overview.json'));
  const bridge=`<script>
    let notify, state={};
    window.pi={state:{watch(fn){notify=fn;fn(state)}, change(fn){fn(state);notify(state)}}};
  </script>`;
  const checks=`<script>
    function verify(ok,label){if(!ok)throw Error(label)}
    try{
      verify($("system").getAttribute("aria-pressed")==="true","system opens first");
      verify(document.querySelectorAll(".frame").length===6,"technology group frames");
      verify(document.querySelector(".frameTitle").textContent.includes("ntfy"),"group technology label");
      verify($("trail").querySelectorAll("button").length===5,"journey steps beside the map");
      verify($("trail").textContent.includes("Inspect the release"),"step action is visible");
      let context=units.get("reviewer").textContent;verify(context.includes("Authorise merge"),"responsibility shown in context");
      $("lanes").click();
      verify($("matrix").querySelectorAll("th.boundary").length===5,"coloured boundary headers keep text");
      const matrix=$("matrix");
      verify($("routes").querySelectorAll("[data-link]").length===9,"connected by default");
      $("routes").querySelector("[data-link=health]").dispatchEvent(new MouseEvent("click"));
      verify(message.relationship==="health" && selected.step==="validate","inspect handoff");
      const panel=$("inspector");
      const bounds=panel.getBoundingClientRect();
      const headers=[...matrix.querySelectorAll("tbody th")].map(th=>th.getBoundingClientRect());
      const overlap=headers.find(r=>r.top>bounds.top && r.bottom<bounds.bottom);
      verify(overlap && panel.contains(document.elementFromPoint(overlap.left+10,overlap.top+5)),"sticky boundary must stay behind panel");
      verify(matrix.querySelector("[data-unit=reviewer] .symbol") && matrix.querySelector("[data-unit=operator] .symbol"),"human roles");
      $("close").click();$("compact").click();verify($("routes").hasAttribute("hidden"),"compact matrix");
      $("compact").click();
      verify(matrix.querySelectorAll(".lead").length===5,"one owner per stage occurrence");
      verify(matrix.querySelectorAll("[data-unit=main]").length===2,"shared component revisited");
      matrix.querySelector("[data-unit=main][data-step=apply]").click();
      verify(selected.step==="apply","select occurrence rather than first match");
      const oldHeading=matrix.rows[0].cells[1].textContent;
      $("swap").click();
      verify(matrix.rows[1].cells[0].textContent===oldHeading,"transpose headers");
      verify(matrix.querySelector("[aria-current=true]").dataset.step==="apply","preserve selection");
      $("system").click();
      const scale=$('scale').textContent;
      $('plus').click();verify(scale!==$('scale').textContent,'zoom');
      $('fit').click();verify(scale===$('scale').textContent,'fit');
      document.querySelector('[aria-label="Expand Planner"]').click();
      units.get('pin').click();$('share').click();
      $('trace').click();verify(document.querySelector('#path [aria-current=true]').dataset.step==='validate','trace');
      $('system').click();document.querySelector('[aria-label="Collapse Planner"]').click();
      verify(!units.has('pin'),'collapse');
      $('journey').value='staging';$('journey').onchange();$('jump').click();
      verify(units.get('pin').getAttribute('aria-current')==='true','reveal');
      $('inspect').click();verify(!$('inspector').hidden && $('sources').textContent.includes('steps.go:462'),'source');
      $('close').click();verify($('inspector').hidden,'close');
      $("journey").value="connect";$("journey").onchange();$("lanes").click();
      $("routes").querySelector("[data-link=consent]").dispatchEvent(new MouseEvent("click"));
      verify($("contract").textContent.includes("pending") && $("stop").hidden,"consent is pending");
      verify(message.handoff.contract.failure.includes("no_consent"),"handoff sent to agent");
      $("routes").querySelector("[data-link=request]").dispatchEvent(new MouseEvent("click"));
      verify($("contract").textContent.includes("401") && !$("contract").textContent.includes("pending"),"request failure");
      $("routes").querySelector("[data-link=staging]").dispatchEvent(new MouseEvent("click"));
      verify($("contract").querySelectorAll(".unknown").length===1,"absence of evidence is explicit");
      $("related").firstChild.click();verify($("contract").hidden && !$("stop").hidden,"return to step");
      document.body.textContent='passed';
    }catch(error){document.body.textContent=String(error)}
  </script>`;
  const dir=mkdtempSync(join(tmpdir(),'astronaut-'));
  try{
    const page=join(dir,'index.html');
    writeFileSync(page,html.replace('<script>',bridge+'<script>').replace('</body>',checks+'</body>'));
    const result=spawnSync(browser,['--headless','--disable-gpu',`--user-data-dir=${dir}/profile`,
      '--window-size=463,800','--dump-dom',page],{encoding:'utf8',timeout:15000});
    assert.equal(result.status,0,result.error?.message ?? result.stderr.slice(-300));
    assert.equal(result.stdout.split('<body>').at(-1).split('</body>')[0].trim().slice(0,120),'passed');
  }finally{rmSync(dir,{recursive:true,force:true})}
});
