// Copyright 2026-present Kuei-chun Chen. All rights reserved.
// report.go

package keyhole

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/simagix/gox"
	"go.mongodb.org/mongo-driver/bson"
)

// LoadKeyholeDocs loads keyhole output documents from either a .bson.gz file
// or an edited .json file produced by --bson2json.
func LoadKeyholeDocs(filename string) ([]bson.M, error) {
	var docs []bson.M
	fd, err := gox.NewFileReader(filename)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(fd)
	if err != nil {
		return nil, err
	}

	if strings.HasSuffix(filename, ".json") {
		for _, chunk := range strings.Split(string(data), jsonDocSeparator+"\n") {
			chunk = strings.TrimSpace(chunk)
			if chunk == "" {
				continue
			}
			var doc bson.M
			if err := bson.UnmarshalExtJSON([]byte(chunk), false, &doc); err != nil {
				return nil, fmt.Errorf("invalid extended JSON: %w", err)
			}
			docs = append(docs, doc)
		}
	} else {
		for _, raw := range splitBSONDocuments(data) {
			var doc bson.M
			if err := bson.Unmarshal(raw, &doc); err != nil {
				return nil, err
			}
			docs = append(docs, doc)
		}
	}
	if len(docs) == 0 {
		return nil, fmt.Errorf("no documents found in %v", filename)
	}
	return docs, nil
}

// GenerateHTMLReport creates a standalone HTML report from a keyhole output
// file (.bson.gz or an edited .json). The report is self-contained and can be
// opened in any browser without a server.
func GenerateHTMLReport(filename string) (string, error) {
	docs, err := LoadKeyholeDocs(filename)
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(docs)
	if err != nil {
		return "", err
	}
	// prevent </script> from breaking out of the embedded data block
	payload = []byte(strings.ReplaceAll(string(payload), "</", "<\\/"))

	os.Mkdir(outdir, 0755)
	basename := filepath.Base(filename)
	for _, ext := range []string{".bson.gz", ".json"} {
		basename = strings.Replace(basename, ext, "", 1)
	}
	ofile := fmt.Sprintf(`%v/%v.html`, outdir, basename)

	tmpl := template.Must(template.New("report").Parse(reportTemplate))
	fh, err := os.Create(ofile)
	if err != nil {
		return ofile, err
	}
	defer fh.Close()
	err = tmpl.Execute(fh, map[string]any{"Payload": template.JS(payload)})
	return ofile, err
}

var reportTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Maobi-style Keyhole Report</title>
<style>
  :root { --bg:#f2f2f2; --card:#fff; --fg:#222; --muted:#777; --accent:#4285F4; --border:#ddd; --code:#f6f8fa; --warn:#d84315; --ok:#0F9D58; }
  @media (prefers-color-scheme: dark) {
    :root { --bg:#16191d; --card:#1f242b; --fg:#e6e9ee; --muted:#9aa3af; --accent:#6ea8ff; --border:#2c333d; --code:#12151a; --warn:#ff7043; --ok:#3ecf8e; }
  }
  * { box-sizing:border-box; }
  body { margin:0; padding:30px 120px; font:14px/1.5 Helvetica,Arial,sans-serif; background:var(--bg); color:var(--fg); }
  h1 { font-size:24px; margin:32px 0 8px; color:var(--accent); border-bottom:2px solid var(--accent); padding-bottom:6px; }
  h2 { font-size:19px; margin:24px 0 8px; color:var(--accent); }
  h3 { font-size:15px; margin:18px 0 6px; }
  h3 a, h3 span.click { color:var(--fg); cursor:pointer; text-decoration:none; }
  .sub { color:var(--muted); margin-bottom:16px; font-size:13px; }
  table { border-collapse:collapse; width:100%; background:var(--card); font-size:13px; margin:8px 0; }
  th,td { text-align:left; padding:6px 10px; border:1px solid var(--border); }
  th { background:var(--code); }
  td.num, th.num { text-align:right; font-variant-numeric:tabular-nums; }
  td.rowtitle { font-weight:600; width:280px; }
  tr:hover td { background:var(--code); }
  a { color:var(--accent); }
  .pass { color:var(--ok); font-weight:600; }
  .panel { background:var(--card); border:1px solid var(--border); border-radius:6px; padding:4px 14px; margin:6px 0 14px; }
  .panel.closed { display:none; }
  pre { background:var(--code); border:1px solid var(--border); border-radius:6px; padding:12px; overflow:auto; max-height:480px; font-size:12px; }
  .toc { background:var(--card); border:1px solid var(--border); border-radius:8px; padding:14px 24px; }
  .toc a { text-decoration:none; }
  .toc .lvl1 { font-weight:700; margin:8px 0 2px; }
  .toc .lvl2 { margin-left:18px; }
  .toc .lvl3 { margin-left:36px; font-size:13px; }
  .cards { display:flex; flex-wrap:wrap; gap:10px; margin:10px 0; }
  .card { background:var(--card); border:1px solid var(--border); border-radius:8px; padding:10px 16px; min-width:150px; }
  .card .v { font-size:18px; font-weight:600; color:var(--accent); word-break:break-all; }
  .card .k { font-size:11px; color:var(--muted); }
  .bar { background:var(--code); border-radius:4px; height:18px; position:relative; overflow:hidden; }
  .bar > div { background:linear-gradient(90deg,#4285F4,#6ea8ff); height:100%; border-radius:4px; }
  .bar span { position:absolute; right:6px; top:0; font-size:11px; line-height:18px; }
  .pie { width:150px; height:150px; border-radius:50%; display:inline-block; }
  .legend { font-size:12px; display:inline-block; vertical-align:top; margin-left:16px; }
  .legend .sw { display:inline-block; width:10px; height:10px; margin-right:6px; border-radius:2px; }
  .idx-key { font-family:Consolas,monospace; font-size:12px; }
  #topbtn { position:fixed; top:16px; right:24px; }
  @media (max-width: 900px) { body { padding:16px; } }
</style>
</head>
<body>
<div align="center">
  <h2><span style="color:#4285F4">Maobi-style</span> <span style="color:#F4B400">report by</span> <span style="color:#0F9D58">Keyhole</span></h2>
  <div class="sub" id="subtitle"></div>
</div>
<div class="toc" id="TOC"></div>
<div id="content"></div>
<script id="keyhole-data" type="application/json">{{.Payload}}</script>
<script>
const docs = JSON.parse(document.getElementById('keyhole-data').textContent);

const headerDocs = docs.filter(d => d.hostInfo);
const primary = headerDocs[0] || docs[0];
const collDocs = docs.filter(d => d.namespace);
collDocs.forEach((c, i) => c.__id = '1.3.' + (i + 1));

const esc = s => String(s ?? '').replace(/[&<>"]/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
const num = n => (typeof n === 'number') ? n.toLocaleString('en-US') : (n ?? '');
const fmtB = n => n == null || n === '' ? '' : (typeof n !== 'number' ? n :
  (n >= 1e9 ? (n/1e9).toFixed(1)+'GB' : n >= 1e6 ? (n/1e6).toFixed(1)+'MB' : n >= 1e3 ? (n/1e3).toFixed(1)+'KB' : n+'B'));
const fmtH = h => h >= 24 ? (h/24).toFixed(1) + ' days' : h.toFixed(1) + ' hours';

// ---------- data preparation ----------
const colls = collDocs.map(c => {
  const st = c.stats || {};
  const dataSize = st.dataSize ?? st.size ?? c.document?.size ?? 0;
  const idxSize = st.totalIndexSize ?? 0;
  const storage = st.storageSize ?? c.document?.storageSize ?? 0;
  const count = st.count ?? c.document?.count ?? 0;
  const avg = count ? dataSize / count : (st.avgObjSize ?? 0);
  const frag = storage > 0 ? Math.max(0, (1 - dataSize / storage) * 100) : 0;
  const idxRatio = dataSize > 0 ? idxSize / dataSize * 100 : 0;
  const idxCount = st.nindexes ?? (c.indexes || []).length;
  return { c, ns: c.namespace, count, dataSize, idxSize, storage, avg, frag, idxRatio, idxCount };
});

function assessRows(rows, anchor) {
  if (!rows.length) return '<span class="pass">all passed</span>';
  let h = '<table><thead><tr><th></th><th>collection</th><th class="num">value</th></tr></thead><tbody>';
  rows.forEach((r, i) => h += '<tr><td class="num">' + (i+1) + '</td><td><a href="#' + anchor + '">' + esc(r[0]) + '</a></td><td class="num">' + r[1] + '</td></tr>');
  return h + '</tbody></table>';
}

// assessments
const assessments = [];
const bigDocs = colls.filter(x => x.avg > 32768).sort((a,b) => b.avg - a.avg)
  .map(x => [x.ns, fmtB(x.avg)]);
assessments.push(['1.1.7', 'Large Document Size Collections (> 32KB)', bigDocs, '']);

const fragRows = colls.filter(x => x.frag > 50).sort((a,b) => b.frag - a.frag)
  .map(x => [x.ns, x.frag.toFixed(1) + '%']);
assessments.push(['1.1.10', 'High Fragmentation Percentage', fragRows, 'data size vs storage size']);

const idxRatioRows = colls.filter(x => x.idxRatio > 20).sort((a,b) => b.idxRatio - a.idxRatio)
  .map(x => [x.ns, x.idxRatio.toFixed(1) + '%']);
assessments.push(['1.1.11', 'High Index to Data Ratio', idxRatioRows, '']);

const manyIdx = colls.filter(x => x.idxCount > 20).sort((a,b) => b.idxCount - a.idxCount)
  .map(x => [x.ns, x.idxCount]);
assessments.push(['1.1.12', 'High Number of Indexes (> 20)', manyIdx, '']);

// redundant indexes: an index whose key set is a prefix of another index
function keyStr(k) { return Object.entries(k || {}).map(([a,b]) => a + ':' + b).join(','); }
const redundant = [], unusedRows = [], uniqueTTL = [], bigArrays = [], deepNest = [];
for (const x of colls) {
  const idxs = (x.c.indexes || []);
  const used = new Set(idxs.map(ix => keyStr(ix.key)));
  let nRed = 0, nUnused = 0;
  for (const ix of idxs) {
    if (ix.name === '_id_') continue;
    if (ix.unique || ix.expireAfterSeconds != null) uniqueTTL.push([x.ns, (ix.unique ? 'unique ' : '') + (ix.expireAfterSeconds != null ? 'TTL(' + ix.expireAfterSeconds + 's) ' : '') + ix.name]);
    const ks = keyStr(ix.key).split(', ');
    for (let l = ks.length - 1; l >= 1; l--) {
      if (used.has(ks.slice(0, l).join(', '))) { nRed++; break; }
    }
    const acc = ix.accesses || (x.c.stats?.accesses);
    if (acc && acc.ops === 0) nUnused++;
  }
  if (nRed) redundant.push([x.ns, nRed]);
  if (nUnused) unusedRows.push([x.ns, nUnused]);

  // sample doc analysis
  const doc = x.c.document;
  const depth = d => d && typeof d === 'object' ? 1 + Math.max(0, ...Object.values(d).map(v => Array.isArray(v) ? (d.__depth||1) : depth(v))) : 0;
  const scan = (d, lvl) => {
    if (!d || typeof d !== 'object') return { deep: 0, arr: false };
    let deep = lvl, arr = false;
    for (const v of Object.values(d)) {
      if (Array.isArray(v) && v.length >= 100) arr = true;
      if (v && typeof v === 'object') { const r = scan(v, lvl + 1); deep = Math.max(deep, r.deep); arr = arr || r.arr; }
    }
    return { deep, arr };
  };
  if (doc && Object.keys(doc).length) {
    const r = scan(doc, 1);
    if (r.arr) bigArrays.push([x.ns, 'yes']);
    if (r.deep >= 4) deepNest.push([x.ns, r.deep]);
  }
}
assessments.push(['1.1.4', 'Redundant Indexes', redundant.sort((a,b) => b[1]-a[1]), '']);
assessments.push(['1.1.5', 'Unused Indexes (no $indexStats access data)', unusedRows, '']);
assessments.push(['1.1.8', 'Document Has Large Array(s)', bigArrays, '']);
assessments.push(['1.1.9', 'Deep Nested Document Collections', deepNest.sort((a,b) => b[1]-a[1]), '']);
assessments.push(['1.1.13', 'List of Unique and/or TTL index(es)', uniqueTTL, '']);

// security check
const secRows = [];
const args = JSON.stringify(primary.getCmdLineOpts || {});
if (!args.includes('"auth"') && !args.includes('tls')) secRows.push(['authentication/TLS not detected in getCmdLineOpts', 'check']);
assessments.push(['1.1.1', 'Security Configurations', secRows, '']);

// replication headroom (oplog window per host doc)
const headRows = headerDocs.map(hd => {
  const op = hd.oplog || {};
  return [hd.host || hd.Host || 'host', fmtH((op.durationInSeconds || 0) / 3600)];
});
assessments.push(['1.1.3', 'Replication Headroom (oplog window)', headRows, '']);
const nCollRow = assessments.length;
assessments.push(['1.1.6', 'Number of Collections: ' + collDocs.length, [], '']);

// ---------- render ----------
let html = '';

// 1.1 Assessment
html += '<h1>1 MongoDB Cluster Stats</h1>';
html += '<h2>1.1 Assessment</h2>';
for (const [id, title, rows, note] of assessments) {
  const open = rows.length ? ' style="display:block"' : ' style="display:none"';
  html += '<h3><span class="click" onclick="tg(\'' + id + '\')">' + id + ' ' + esc(title) + '</span></h3>';
  html += '<div class="panel' + (rows.length ? '' : ' closed') + '" id="' + id + '">' + (note ? '<div class="sub">' + note + '</div>' : '') + assessRows(rows, id) + '</div>';
}

// 1.2 Cluster details
html += '<h2>1.2 MongoDB Cluster Details</h2>';
const bi = primary.buildInfo || {}, hi = primary.hostInfo || {}, ss = primary.serverStatus || {};
html += '<div class="cards">' + [
  ['Version', bi.version || primary.version || ''],
  ['Git Commit', (bi.gitVersion || '').slice(0, 12)],
  ['Cluster', primary.cluster || ''],
  ['Host', primary.host || primary.Host || ''],
  ['OS', (hi.os?.name || '') + ' ' + (hi.os?.version || '')],
  ['Process', ss.process || hi.process || ''],
  ['Cores', hi.system?.numCores ?? ''],
  ['Memory', fmtB((hi.system?.memSizeMB || 0) * 1e6)],
].map(([k, v]) => '<div class="card"><div class="v">' + esc(v || 'N/A') + '</div><div class="k">' + esc(k) + '</div></div>').join('') + '</div>';

// storage chart: databases + top collections
const dbs = primary.databases || [];
if (dbs.length) {
  html += '<h3>1.2.3 Databases Summary</h3><table><tr><th>Database</th><th>Size on Disk</th><th>Collections</th><th>Share</th></tr>';
  const total = dbs.reduce((s, d) => s + (d.sizeOnDisk || 0), 0) || 1;
  let acc = 0, stops = [], colors = ['#4285F4','#0F9D58','#F4B400','#DB4437','#9C27B0','#00ACC1','#FF7043','#7CB342'];
  dbs.forEach((d, i) => {
    const pct = (d.sizeOnDisk || 0) / total * 100;
    stops.push(colors[i % colors.length] + ' ' + acc.toFixed(1) + '% ' + (acc + pct).toFixed(1) + '%');
    acc += pct;
    html += '<tr><td>' + esc(d.name) + '</td><td class="num">' + fmtB(d.sizeOnDisk) + '</td><td class="num">' + num((d.collections || []).length) + '</td><td class="num">' + pct.toFixed(1) + '%</td></tr>';
  });
  html += '</table>';
  if (dbs.length > 1) {
    html += '<div style="margin:10px 0"><div class="pie" style="background:conic-gradient(' + stops.join(',') + ')"></div>';
    html += '<div class="legend">' + dbs.map((d, i) => '<div><span class="sw" style="background:' + colors[i % colors.length] + '"></span>' + esc(d.name) + ' (' + fmtB(d.sizeOnDisk) + ')</div>').join('') + '</div></div>';
  }
}
// top collections by data size
const topColls = [...colls].sort((a, b) => b.dataSize - a.dataSize).slice(0, 10);
const mx = topColls[0]?.dataSize || 1;
html += '<h3>Top 10 Collections by Data Size</h3>';
for (const t of topColls) html += '<div style="margin:4px 0"><div style="font-size:12px;margin-bottom:2px"><a href="#' + t.c.__id + '">' + esc(t.ns) + '</a></div><div class="bar"><div style="width:' + Math.max(2, t.dataSize / mx * 100) + '%"></div><span>' + fmtB(t.dataSize) + '</span></div></div>';

// chunk distribution
const chunkShards = {};
for (const c of collDocs) for (const ch of (c.chunks || [])) {
  const r = chunkShards[ch.shard] = chunkShards[ch.shard] || { n: 0, size: 0 };
  r.n++; r.size += ch.size || 0;
}
if (Object.keys(chunkShards).length) {
  html += '<h3>Chunk Distribution by Shard</h3><table><tr><th>Shard</th><th>Chunks</th><th>Size</th></tr>';
  for (const [sh, v] of Object.entries(chunkShards)) html += '<tr><td>' + esc(sh) + '</td><td class="num">' + num(v.n) + '</td><td class="num">' + fmtB(v.size) + '</td></tr>';
  html += '</table>';
}

// 1.3 collection sections
html += '<h1>2 Collections Stats</h1>';
for (const x of colls) {
  html += '<h3 id="' + x.c.__id + '"><a href="#TOC">' + esc(x.c.__id) + ' ' + esc(x.ns) + '</a></h3>';
  html += '<table><tbody>' + [
    ['Number of Documents', num(x.count)],
    ['Average Document Size', fmtB(Math.round(x.avg))],
    ['Data Size', fmtB(x.dataSize)],
    ['Indexes Size', fmtB(x.idxSize)],
    ['Storage Size', fmtB(x.storage)],
    ['Data File Fragmentation', x.frag.toFixed(1) + '%'],
    ['Index to Data Ratio', x.idxRatio.toFixed(1) + '%'],
    ['Number of Indexes', num(x.idxCount)],
  ].map(([k, v]) => '<tr><td class="rowtitle">' + k + '</td><td align="right">' + v + '</td></tr>').join('') + '</tbody></table>';

  const doc = x.c.document;
  if (doc && Object.keys(doc).length) {
    html += '<p><span class="click" onclick="tg(\'sample-' + x.c.__id + '\')"><strong>Sample Document</strong></span></p><div class="panel closed" id="sample-' + x.c.__id + '"><pre>' + esc(JSON.stringify(doc, null, 2)) + '</pre></div>';
  }
  const idxs = x.c.indexes || [];
  if (idxs.length) {
    html += '<p><span class="click" onclick="tg(\'idx-' + x.c.__id + '\')"><strong>Indexes</strong></span></p><div class="panel" id="idx-' + x.c.__id + '">';
    html += '<table><thead><tr><th></th><th>name</th><th>key</th><th>unique</th><th>TTL</th></tr></thead><tbody>';
    idxs.forEach((ix, i) => html += '<tr><td class="num">' + (i + 1) + '</td><td>' + esc(ix.name) + '</td><td class="idx-key">' + esc(keyStr(ix.key)) + '</td><td>' + esc(ix.unique || '') + '</td><td>' + esc(ix.expireAfterSeconds >= 0 ? ix.expireAfterSeconds + 's' : '') + '</td></tr>');
    html += '</tbody></table></div>';
  }
  const chks = x.c.chunks || [];
  if (chks.length) {
    const per = {};
    for (const ch of chks) per[ch.shard] = (per[ch.shard] || 0) + 1;
    html += '<p><span class="click" onclick="tg(\'chk-' + x.c.__id + '\')"><strong>Chunks (' + chks.length + ')</strong></span></p><div class="panel" id="chk-' + x.c.__id + '"><table><tr><th>Shard</th><th>Chunks</th></tr>';
    for (const [sh, n] of Object.entries(per)) html += '<tr><td>' + esc(sh) + '</td><td class="num">' + num(n) + '</td></tr>';
    html += '</table></div>';
  }
}

document.getElementById('content').innerHTML = html;
document.getElementById('subtitle').textContent =
  (primary.host || primary.Host || '') + ' | MongoDB v' + (bi.version || primary.version || '') +
  ' | ' + collDocs.length + ' collections | generated ' + new Date().toLocaleString() + ' by keyhole --report';

// TOC
let toc = '<div class="lvl1">Table of Contents</div>';
toc += '<div class="lvl2"><a href="#content">1 MongoDB Cluster Stats</a></div>';
toc += '<div class="lvl3">' + assessments.filter(a => a[2].length).map(a => '<a href="#' + a[0] + '">' + a[0] + ' ' + esc(a[1]) + '</a>').join(' &middot; ') + '</div>';
toc += '<div class="lvl2"><a href="#content">2 Collections Stats (' + collDocs.length + ')</a></div>';
document.getElementById('TOC').innerHTML = toc;

function tg(id) {
  const el = document.getElementById(id);
  if (el) el.classList.toggle('closed');
}
</script>
</body>
</html>
`
