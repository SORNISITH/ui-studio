const $ = id => document.getElementById(id), copy = value => structuredClone(value), base = location.pathname.replace(/\/$/, '');
const BOXES = ['page', 'frame', 'form', 'navigation', 'footer'], FIELDS = ['input', 'textarea', 'select', 'checkbox'], isBox = n => BOXES.includes(n.type), isEnd = n => n.type === 'navigation' || n.type === 'footer';
let name = '', version = '', doc = { type: 'page', title: '', nodes: [] }, saved = '', past = [], future = [], lastKey = '';
let picked = null, screen = 1280, zoom = 1, fitted = true, turn = 0, drag = null, writing = false, clip = null;
const view = $('view'), page = () => view.contentDocument;

const say = (text, kind = '') => { $('state').textContent = text; $('state').className = kind; };
const body = () => ({ title: doc.title, nodes: doc.nodes }), text = () => JSON.stringify(body());
async function send(url, data) {
  const r = await fetch(base + url, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(data) });
  if (!r.ok) throw new Error((await r.json().catch(() => ({}))).error || 'The app does not answer.');
  return r;
}

/* the tree: a path is "0.2.1", the page itself is "" */
const steps = path => path === '' ? [] : path.split('.').map(Number), join = (path, i) => path === '' ? String(i) : path + '.' + i;
const get = path => steps(path).reduce((n, i) => n?.nodes?.[i], doc), above = path => steps(path).slice(0, -1).join('.');
const inside = (path, box) => path === box || box === '' || path.startsWith(box + '.');
function* walk(n = doc, path = '') { for (const [i, c] of (n.nodes || []).entries()) { const p = join(path, i); yield [c, p]; yield* walk(c, p); } }
const pathOf = node => { for (const [n, p] of walk()) if (n === node) return p; return null; };
const slug = s => { const t = s.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^[^a-z]+|-+$/g, '').slice(0, 60); return t; };
// layerOf: the page is the ground, the blocks lie on it, their elements on the blocks.
const LAYERS = [['Page', 'The page itself, the ground for everything.'], ['Section', 'A block of the page. Other modules can move it.'], ['Element', 'An element inside a section. Change it here.']];
const layerOf = path => { const n = steps(path).length, [word, help] = LAYERS[Math.min(n, 2)]; return { tag: `L${n + 1} ${word}`, help }; };
const title = n => n.name || (n.text ? n.text.slice(0, 26) : n.type);

// fits: what can be inside what.
function fits(node, path) {
  const box = get(path);
  if (!box || !isBox(box)) return false;
  if (isEnd(node)) return path === '';
  const form = n => n.type === 'form' || (n.nodes || []).some(form);
  if (form(node)) for (let p = path; p !== ''; p = above(p)) if (get(p).type === 'form') return false;
  return true;
}
function unique(node) {
  const used = new Set([...walk()].map(([n]) => n.name));
  const fix = n => { if (n.name && !isEnd(n)) { const start = n.name.replace(/-\d+$/, ''); for (let i = 2; used.has(n.name); i++) n.name = `${start}-${i}`; used.add(n.name); } (n.nodes || []).forEach(fix); };
  fix(node);
  return node;
}

/* changes, each one can be undone */
function remember(key = '') {
  if (key && key === lastKey) return;
  lastKey = key; past.push(text()); future = [];
  if (past.length > 200) past.shift();
}
function back(forward) {
  const from = forward ? future : past, to = forward ? past : future;
  if (!from.length) return;
  to.push(text()); Object.assign(doc, JSON.parse(from.pop())); lastKey = '';
  if (picked && !get(picked)) picked = null;
  show();
}
function put(node, path, index) {
  const old = pathOf(node), box = get(path);
  remember();
  let wrapped = node;
  if (path === '' && !isBox(node)) wrapped = { type: 'frame', name: 'section', padY: 32, padX: 24, gap: 16, nodes: [node] };
  const mark = {};
  if (old !== null) { const from = get(above(old)).nodes; from[from.indexOf(node)] = mark; } else unique(node);
  if (wrapped !== node) unique(wrapped);
  (box.nodes ||= []).splice(index, 0, wrapped);
  if (old !== null) { const clean = n => { if (n.nodes) { n.nodes = n.nodes.filter(c => c !== mark); n.nodes.forEach(clean); } }; clean(doc); }
  const rank = n => n.type === 'navigation' ? 0 : n.type === 'footer' ? 2 : 1;
  doc.nodes = doc.nodes.map((n, i) => [n, i]).sort(([a, i], [b, j]) => rank(a) - rank(b) || i - j).map(([n]) => n);
  picked = pathOf(node);
  show();
}
// add: into the picked frame, after the picked element, or at the end of the page.
function add(node, block) {
  let path = block ? '' : picked ?? '', index = get(path)?.nodes?.length ?? 0;
  while (path !== '' && !fits(node, path)) { index = steps(path).at(-1) + 1; path = above(path); }
  if (path === '') index = picked && !isEnd(node) ? steps(picked)[0] + 1 : doc.nodes.length;
  put(node, path, index);
  boxOf(picked)?.scrollIntoView({ block: 'nearest' });
}
function remove() { if (!picked) return; remember(); const i = steps(picked).at(-1); get(above(picked)).nodes.splice(i, 1); picked = above(picked) || null; show(); }
function double() { if (picked) put(copy(get(picked)), above(picked), steps(picked).at(-1) + 1); }
function shift(by) {
  if (!picked) return;
  const list = get(above(picked)).nodes, i = steps(picked).at(-1), to = i + by;
  if (to < 0 || to >= list.length || isEnd(list[i]) || isEnd(list[to])) return;
  remember(); [list[i], list[to]] = [list[to], list[i]]; picked = join(above(picked), to); show();
}
function set(key, value, live) {
  const n = get(picked);
  remember(live ? picked + key : '');
  if (value === '' || value === 0 || value === false || value == null || Array.isArray(value) && !value.length) delete n[key]; else n[key] = value;
  show(live);
}

/* show it: the server writes the HTML, the same as in the export */
async function show(live) {
  const now = ++turn, dirty = text() !== saved;
  $('undo').disabled = !past.length; $('redo').disabled = !future.length; $('save').disabled = !dirty && !!version;
  layers(); if (!live) settings();
  try {
    const data = await (await send('/preview', body())).json();
    if (now !== turn) return;
    page().getElementById('own').textContent = data.css + 'body{min-height:0!important}[data-box]:empty{min-height:64px;outline:1px dashed #8a94a0;outline-offset:-6px}[data-text]:empty::before{content:"…"}';
    page().body.innerHTML = data.html;
    for (const img of page().images) img.onload = img.onerror = size;
    say(dirty ? 'Not saved' : version ? 'Saved' : ''); size();
  } catch (error) { if (now === turn) say(error.message, 'bad'); }
}
function size() {
  const stage = $('stage');
  if (fitted) zoom = Math.min(1, (stage.clientWidth - 48) / screen);
  view.style.width = screen + 'px'; view.style.transform = `scale(${zoom})`;
  const high = Math.max(page().body?.offsetHeight || 0, 480);
  stage.style.background = getComputedStyle(page().body).backgroundColor; // no sheet, only the crop marks show where the page ends
  view.style.height = high + 'px'; $('sheet').style.width = screen * zoom + 'px'; $('sheet').style.height = high * zoom + 'px';
  $('fit').textContent = Math.round(zoom * 100) + '%';
  for (const b of document.querySelectorAll('[data-screen]')) b.setAttribute('aria-pressed', +b.dataset.screen === screen);
  frame();
}
const boxOf = path => path === '' ? page().body : page().querySelector(`[data-id="${path}"]`), rect = path => boxOf(path)?.getBoundingClientRect();
const place = (e, x, y, w, h) => { e.hidden = false; Object.assign(e.style, { left: x * zoom + 'px', top: y * zoom + 'px', width: Math.max(w * zoom, 3) + 'px', height: Math.max(h * zoom, 3) + 'px' }); };
function frame() {
  const r = picked && rect(picked);
  if (!r) { $('pick').hidden = true; return; }
  place($('pick'), r.x, r.y, r.width, r.height);
  $('pick').className = r.top * zoom < 20 ? 'in' : ''; $('pick').firstChild.textContent = title(get(picked));
  $('pick').lastChild.hidden = above(picked) === '' || get(above(picked)).flow === 'grid';
}
function pick(path) { picked = path || null; lastKey = ''; layers(); settings(); frame(); }

function layers() {
  $('layers').replaceChildren(...[[doc, ''], ...walk()].map(([n, p]) => {
    const b = make('button', { type: 'button', title: n.type }, make('span', { textContent: p ? title(n) : 'Page' }), make('small', { textContent: layerOf(p).tag }));
    b.style.setProperty('--deep', steps(p).length); b.setAttribute('aria-current', p === (picked || ''));
    b.onclick = () => { pick(p); boxOf(p)?.scrollIntoView({ block: 'nearest' }); $('layers').querySelector('[aria-current=true]')?.focus(); };
    return b;
  }));
  $('layers').querySelector('[aria-current=true]')?.scrollIntoView({ block: 'nearest' });
}

/* settings of the picked element */
const has = (...types) => n => types.includes(n.type), wrote = has('heading', 'text', 'link', 'button', 'badge', 'image', ...FIELDS);
const SET = [
  ['Content'],
  ['text', 'Text', 'area', wrote], ['href', 'Address, like /shop or #prices', 'text', has('link', 'button')], ['href', 'Send to, like /api/contact', 'text', has('form')], ['src', 'Image address, like /art/tea.jpg', 'text', has('image')],
  ['items', n => n.type === 'table' ? 'Rows, cells with |' : 'Choices, one on each line', 'lines', has('table', 'select')], ['placeholder', 'Example in the field', 'text', has('input', 'textarea')],
  ['input', 'Kind', { '': 'Text', email: 'Email', tel: 'Phone', number: 'Number', date: 'Date', password: 'Password', search: 'Search' }, has('input')], ['level', 'Heading', { '': 'H2', 1: 'H1', 3: 'H3', 4: 'H4' }, has('heading'), Number],
  ['look', 'Look', { '': 'Normal', primary: 'Main' }, has('button')], ['required', 'Required', 'check', has(...FIELDS)],
  ['Layout'],
  ['flow', 'Direction', { '': 'Column', row: 'Row', grid: 'Grid' }, isBox], ['columns', 'Columns', 'number', n => n.flow === 'grid', 12], ['gap', 'Gap', 'number', isBox],
  ['align', 'Align', { '': 'Normal', start: 'Start', center: 'Center', end: 'End', stretch: 'Stretch' }, isBox], ['justify', 'Spread', { '': 'Start', center: 'Center', end: 'End', between: 'Between' }, n => isBox(n) && n.flow !== 'grid'],
  ['padY', 'Space above, below', 'number', isBox], ['padX', 'Space left, right', 'number', isBox],
  ['width', 'Width', 'width', () => above(picked) !== ''], ['height', 'Height, at least', 'number', n => isBox(n) || n.type === 'image'], ['span', 'Columns it takes', 'number', () => get(above(picked)).flow === 'grid', 12],
  ['keep', 'Same direction on phones', 'check', n => n.flow], ['hide', 'Hide on phones', 'check', () => true],
  ['Look'],
  ['back', 'Background', 'color', n => isBox(n)], ['color', 'Text color', 'color', n => n.type !== 'divider' && n.type !== 'image'],
  ['size', 'Text size', 'number', n => !['divider', 'image'].includes(n.type)], ['textAlign', 'Text', { '': 'Left', center: 'Center', right: 'Right' }, n => isBox(n) || has('heading', 'text')(n)], ['round', 'Round corners', 'number', n => isBox(n) || n.type === 'image'],
  ['bold', 'Bold', 'check', n => has('text', 'link')(n)], ['border', 'Border', 'check', n => isBox(n) || n.type === 'image'], ['shadow', 'Shadow', 'check', n => isBox(n) || n.type === 'image'],
];
const make = (tag, props = {}, ...children) => { const e = Object.assign(document.createElement(tag), props); e.append(...children); return e; };
function settings() {
  const n = picked ? get(picked) : null, out = [];
  if (!n) {
    const input = make('input', { value: doc.title, maxLength: 100, oninput: () => { remember('title'); doc.title = input.value; show(true); } });
    $('settings').replaceChildren(make('p', {}, make('b', { textContent: 'Page' }), ' ', make('small', { textContent: layerOf('').tag })), make('p', { textContent: layerOf('').help }), make('label', { className: 'wide' }, 'Title', input), make('p', { textContent: 'Drag a component onto the page. Click an element to change it, double-click a text to write.' }));
    return;
  }
  const { tag, help } = layerOf(picked);
  out.push(make('p', {}, make('b', { textContent: title(n) }), ' ', make('small', { textContent: tag })), make('p', { textContent: help }));
  const button = (label, onclick, className = '') => make('button', { type: 'button', textContent: label, onclick, className });
  out.push(make('div', { className: 'wide row' }, button('Up', () => shift(-1)), button('Down', () => shift(1)), button('Outer', () => pick(above(picked))), button('Copy', double), button('Delete', remove, 'bad')));
  if (!isEnd(n)) {
    const input = make('input', { value: n.name || '', maxLength: 60, onchange: () => { const value = slug(input.value); input.value = value; if (value !== (n.name || '')) { set('name', ''); if (value) { const own = unique({ name: value }); n.name = own.name; } show(); } } });
    out.push(make('label', { className: 'wide' }, FIELDS.includes(n.type) ? 'Name of the field' : 'Name of the layer', input));
  }
  for (const [key, label, kind, when, extra] of SET) {
    if (!kind) { out.push(make('h2', { textContent: key })); continue; }
    if (!when(n)) continue;
    const caption = typeof label === 'function' ? label(n) : label;
    if (kind === 'check') out.push(make('label', { className: 'check wide' }, make('input', { type: 'checkbox', checked: !!n[key], onchange: e => set(key, e.target.checked) }), caption));
    else if (kind === 'number') out.push(make('label', {}, caption, make('input', { type: 'number', min: 0, max: extra || 2000, value: n[key] ?? '', oninput: e => set(key, Math.min(Math.max(Math.round(+e.target.value) || 0, 0), extra || 2000), true) })));
    else if (kind === 'text') out.push(make('label', { className: 'wide' }, caption, make('input', { value: n[key] || '', onchange: e => set(key, e.target.value.trim()) })));
    else if (kind === 'area') out.push(make('label', { className: 'wide' }, n.type === 'image' ? 'What it shows' : caption, make('textarea', { rows: 2, value: n[key] || '', oninput: e => set(key, e.target.value, true) })));
    else if (kind === 'lines') out.push(make('label', { className: 'wide' }, caption, make('textarea', { rows: 5, value: (n[key] || []).join('\n'), oninput: e => set(key, e.target.value.split('\n').filter(l => l.trim()), true) })));
    else if (kind === 'color') out.push(make('fieldset', { className: 'wide' }, make('legend', { textContent: caption }), make('div', { className: 'colors' }, ...['', ...DATA.colors].map(c => {
      const b = make('button', { type: 'button', title: c || 'none', ariaLabel: c || 'none', className: c ? '' : 'none', onclick: () => set(key, c) });
      if (c) b.style.background = getComputedStyle(page().documentElement).getPropertyValue('--' + c) || '';
      b.style.colorScheme = getComputedStyle(page().documentElement).colorScheme;
      b.setAttribute('aria-pressed', (n[key] || '') === c); return b;
    }))));
    else if (kind === 'width') {
      const own = /^\d/.test(n.width || ''), choice = make('select', { onchange: () => set('width', choice.value === 'px' ? String(Math.round(rect(picked).width)) : choice.value) }, ...Object.entries({ '': 'Normal', fill: 'Fill', hug: 'As small as possible', px: 'In px' }).map(([v, t]) => new Option(t, v)));
      choice.value = own ? 'px' : n.width || '';
      out.push(make('label', {}, caption, choice));
      if (own) out.push(make('label', {}, 'px', make('input', { type: 'number', min: 1, max: 2000, value: n.width, oninput: e => { const w = Math.round(+e.target.value); if (w > 0 && w <= 2000) set('width', String(w), true); } })));
    } else {
      const choice = make('select', { onchange: () => set(key, extra && choice.value ? extra(choice.value) : choice.value) }, ...Object.entries(kind).map(([v, t]) => new Option(t, v)));
      choice.value = n[key] ?? ''; if (choice.selectedIndex < 0) choice.value = '';
      out.push(make('label', {}, caption, choice));
    }
  }
  out.push(make('div', { className: 'wide row' }, button('Save as component', saveComponent)));
  $('settings').replaceChildren(...out.filter((e, i) => e.localName !== 'h2' || out[i + 1].localName !== 'h2')); // no title without settings
}

/* the mouse on the page */
const spot = e => { const r = $('cover').getBoundingClientRect(); return { x: (e.clientX - r.left) / zoom, y: (e.clientY - r.top) / zoom, in: e.clientX >= r.left && e.clientX <= r.right && e.clientY >= r.top && e.clientY <= r.bottom }; };
const under = (x, y) => page().elementFromPoint(x, y)?.closest('[data-id]')?.dataset.id ?? '';
// target: the frame under the mouse and the place between its elements.
// A frame over its neighbour changes the order; with Ctrl, or when the neighbour is empty, it goes inside. A ready block stays on the page.
function target(node, x, y, deep, block) {
  const own = pathOf(node);
  let path = block ? '' : under(x, y);
  if (own !== null && !deep && isBox(node)) {
    const parent = above(own), near = path !== parent && inside(path, parent) && join(parent, steps(path)[steps(parent).length]);
    if (near && get(near).nodes?.length) path = parent;
  }
  if (own !== null && inside(path, own)) path = above(own);
  while (path !== '' && !fits(node, path)) path = above(path);
  const r = path && rect(path), edge = 7 / zoom;
  if (r && (y < r.top + edge || y > r.bottom - edge) && fits(node, above(path))) path = above(path);
  const box = get(path), across = box.flow === 'row' || box.flow === 'grid', all = (box.nodes || []).map((n, i) => ({ i, n, r: rect(join(path, i)) })).filter(o => o.n !== node && o.r && o.r.width);
  if (!all.length) { const b = rect(path); return { path, index: 0, line: [b.left, b.top, b.width, 3 / zoom] }; }
  const next = all.find(o => across ? y < o.r.top || y < o.r.bottom && x < o.r.left + o.r.width / 2 : y < o.r.top + o.r.height / 2), o = next || all.at(-1), b = o.r, thick = 3 / zoom;
  return { path, index: next ? o.i : o.i + 1, line: across ? [next ? b.left - thick * 1.5 : b.right + thick / 2, b.top, thick, b.height] : [b.left, next ? b.top - thick : b.bottom, b.width, thick] };
}
$('cover').onpointerdown = e => {
  if (e.button) return;
  const { x, y } = spot(e), hit = under(x, y);
  document.activeElement?.blur();
  if (e.target === $('pick').lastChild) { drag = { resize: true, start: rect(picked), x: e.clientX }; return; }
  // the picked frame moves as one, also when the mouse is on something inside it
  const path = picked && hit !== '' && inside(hit, picked) ? picked : hit;
  drag = { node: path === '' ? null : get(path), hit, x: e.clientX, y: e.clientY, moved: false };
  if (path !== picked) pick(path);
};
$('cover').onpointermove = e => {
  if (drag) return;
  const { x, y } = spot(e), path = under(x, y), r = path && path !== picked && rect(path);
  if (r) place($('hover'), r.x, r.y, r.width, r.height); else $('hover').hidden = true;
};
$('cover').onpointerleave = () => { $('hover').hidden = true; };
addEventListener('pointermove', e => {
  if (!drag) return;
  if (drag.resize) { drag.width = Math.max(24, Math.round(drag.start.width + (e.clientX - drag.x) / zoom)); place($('pick'), drag.start.x, drag.start.y, drag.width, drag.start.height); return; }
  if (!drag.node || !drag.moved && Math.hypot(e.clientX - drag.x, e.clientY - drag.y) < 5) return;
  drag.moved = true; $('hover').hidden = true;
  const float = $('float'), at = spot(e), stage = $('stage').getBoundingClientRect(), seen = e.clientX > stage.left && e.clientX < stage.right && e.clientY > stage.top && e.clientY < stage.bottom;
  float.hidden = false; float.textContent = title(drag.node); float.style.left = e.clientX + 14 + 'px'; float.style.top = e.clientY + 10 + 'px';
  drag.to = seen ? target(drag.node, at.x, at.y, e.ctrlKey || e.metaKey, drag.block) : null;
  if (drag.to) place($('line'), ...drag.to.line); else $('line').hidden = true;
  if (seen && e.clientY < stage.top + 40) $('stage').scrollBy(0, -16); else if (seen && e.clientY > stage.bottom - 40) $('stage').scrollBy(0, 16);
});
function drop(cancel) {
  const d = drag; drag = null; $('line').hidden = $('float').hidden = true;
  if (!d) return;
  if (d.resize) { if (d.width && !cancel) set('width', String(Math.min(d.width, 2000))); else frame(); return; }
  if (d.moved) { if (d.to && !cancel) put(d.node, d.to.path, d.to.index); }
  else if (d.hit !== undefined && !cancel) pick(d.hit);
}
addEventListener('pointerup', () => drop(false)); addEventListener('pointercancel', () => drop(true));
$('cover').ondblclick = e => {
  const { x, y } = spot(e), path = under(x, y), n = path && get(path), box = path && boxOf(path), target = box && (box.matches('[data-text]') ? box : box.querySelector(':scope>[data-text]'));
  if (!target) return;
  writing = true; pick(path); $('cover').style.pointerEvents = 'none'; $('pick').hidden = true;
  target.contentEditable = 'plaintext-only'; target.style.outline = 'none'; target.focus();
  page().getSelection().selectAllChildren(target);
  let done = false;
  const end = keep => {
    if (done) return;
    done = true; writing = false; $('cover').style.pointerEvents = '';
    const value = target.innerText.replace(/\n$/, '');
    if (keep && value !== (n.text || '')) set('text', value); else show();
  };
  target.onblur = () => end(true);
  target.onkeydown = e => { e.stopPropagation(); if (e.key === 'Escape') end(false); else if (e.key === 'Enter' && (n.type !== 'text' || e.ctrlKey)) { e.preventDefault(); end(true); } };
};
$('stage').addEventListener('wheel', e => { if (e.ctrlKey) { e.preventDefault(); scale(zoom * (e.deltaY < 0 ? 1.1 : 1 / 1.1)); } }, { passive: false });
const scale = to => { fitted = false; zoom = Math.min(2, Math.max(.2, to)); size(); };

/* library: ready components, and your saved designs */
function library() {
  const find = $('find').value.toLowerCase(), item = (label, icon, node, block) => {
    const b = make('button', { type: 'button', title: 'Drag it onto the page, or click' }, make('span', { textContent: icon, ariaHidden: 'true' }), label);
    b.onpointerdown = e => { if (!e.button) { b.releasePointerCapture?.(e.pointerId); drag = { node: copy(node()), x: e.clientX, y: e.clientY, moved: false, block }; } };
    b.onclick = e => { if (e.detail === 0 || Math.hypot(e.clientX - b.x0, e.clientY - b.y0) < 5) add(copy(node()), block); };
    b.addEventListener('pointerdown', e => { b.x0 = e.clientX; b.y0 = e.clientY; });
    return b;
  };
  const group = (label, items, note = '') => items.length || note ? [make('section', {}, make('h2', { textContent: label }), items.length ? make('div', {}, ...items) : make('p', { textContent: note }))] : [];
  const mine = Object.entries(DATA.designs).filter(([k]) => k !== name && k.includes(find)).map(([k, d]) => item(k, '◆', () => {
    const nodes = d.nodes || [], inner = nodes.length === 1 ? nodes : nodes.filter(n => !isEnd(n));
    return inner.length === 1 ? inner[0] : { type: 'frame', name: k, nodes: inner };
  }));
  $('library').replaceChildren(...DATA.library.flatMap(g => group(g.group, g.items.filter(i => i.label.toLowerCase().includes(find)).map(i => item(i.label, i.icon, () => i.node, g.group === 'Blocks')))), ...group('My components', mine, find ? '' : 'Pick an element and press “Save as component”.'));
}

/* designs */
function ask(caption, note, value = '') {
  const box = $('ask'); $('ask_title').textContent = caption; $('ask_note').textContent = note; $('ask_name').value = value; box.returnValue = ''; box.showModal();
  return new Promise(done => { box.onclose = () => done(box.returnValue === 'ok' ? $('ask_name').value : ''); });
}
const nice = s => (s[0].toUpperCase() + s.slice(1)).replaceAll('-', ' ');
function menu() { $('design').replaceChildren(...[...new Set([...Object.keys(DATA.designs), name])].sort().map(n => new Option(n, n))); $('design').value = name; }
function open(next, fresh) {
  name = next; const d = DATA.designs[name] || fresh; version = d.version || '';
  doc = { type: 'page', title: d.title, nodes: copy(d.nodes || []) }; saved = version ? text() : ''; past = []; future = []; picked = null; lastKey = '';
  localStorage.uiStudio = name; menu(); library(); show(); $('stage').scrollTo(0, 0);
}
const leave = () => text() === saved || !version && !past.length || confirm('This design is not saved. Leave it?');
async function save() {
  const now = body(), json = text();
  try { version = (await (await send('/designs/' + name, { ...now, version })).json()).version; saved = json; DATA.designs[name] = { ...copy(now), version }; $('save').disabled = text() === saved; say(text() === saved ? 'Saved' : 'Not saved', 'good'); } catch (error) { say(error.message, 'bad'); }
}
async function saveComponent() {
  const node = copy(get(picked)), key = await ask('Save as component', 'It is a design of its own: use it on every page, or export it.', slug(node.name || node.type));
  if (!key) return;
  if (DATA.designs[key] || key === name) return say(`There is already a design “${key}”.`, 'bad');
  const d = { title: nice(key), nodes: [node] };
  try { d.version = (await (await send('/designs/' + key, d)).json()).version; DATA.designs[key] = d; menu(); library(); say(`Component “${key}” saved`, 'good'); } catch (error) { say(error.message, 'bad'); }
}
$('new').onclick = async () => {
  if (!leave()) return;
  const key = await ask('New design', 'It is also the name of the module: price-list → price-list-ui');
  if (!key) return;
  if (DATA.designs[key]) return say(`There is already a design “${key}”.`, 'bad');
  open(key, { title: nice(key), nodes: [] });
};
$('design').onchange = () => { const next = $('design').value; if (leave()) open(next); else $('design').value = name; };
$('save').onclick = save;
$('export').onclick = async () => {
  try {
    const r = await send('/export/' + name, body()), link = make('a', { href: URL.createObjectURL(await r.blob()), download: /filename="(.+)"/.exec(r.headers.get('Content-Disposition'))[1] });
    link.click(); setTimeout(() => URL.revokeObjectURL(link.href), 10000); say(link.download + ' is in your downloads', 'good');
  } catch (error) { say(error.message, 'bad'); }
};
$('undo').onclick = () => back(false); $('redo').onclick = () => back(true);
$('less').onclick = () => scale(zoom / 1.2); $('more').onclick = () => scale(zoom * 1.2); $('fit').onclick = () => { fitted = true; size(); };
for (const b of document.querySelectorAll('[data-screen]')) b.onclick = () => { screen = +b.dataset.screen; fitted = true; size(); };
$('theme').append(new Option('Light', 'light'), new Option('Dark', 'dark'), ...DATA.themes.map(t => new Option(t.name, t.name)));
$('theme').onchange = () => { const t = $('theme').value, theme = DATA.themes.find(o => o.name === t); page().documentElement.dataset.theme = theme ? '' : t; page().getElementById('theme').textContent = theme ? theme.css : ''; settings(); size(); };
$('find').oninput = library;
addEventListener('keydown', e => {
  const ctrl = e.ctrlKey || e.metaKey, key = e.key.toLowerCase(), typing = /^(input|select|textarea)$/i.test(e.target.localName || '');
  if (writing || $('ask').open) return;
  if (ctrl && key === 's') { e.preventDefault(); return save(); }
  if (key === 'escape' && drag) return drop(true);
  if (typing) return;
  const run = (work) => { e.preventDefault(); work(); };
  if (ctrl) {
    if (key === 'z') run(() => back(e.shiftKey)); else if (key === 'd') run(double);
    else if (key === 'c' && picked && !getSelection().toString()) run(() => { clip = copy(get(picked)); say('Copied'); }); else if (key === 'v' && clip) run(() => add(copy(clip)));
    return;
  }
  if (!picked) return;
  if (key === 'escape') run(() => pick(above(picked)));
  else if (key === 'delete' || key === 'backspace') run(remove);
  else if (key === 'arrowup' || key === 'arrowleft') run(() => shift(-1));
  else if (key === 'arrowdown' || key === 'arrowright') run(() => shift(1));
});
addEventListener('beforeunload', e => { if (text() !== saved && (version || past.length)) e.preventDefault(); });
new ResizeObserver(size).observe($('stage'));

page().open(); page().write('<!doctype html><html data-theme="light"><head><style id="theme"></style><style id="own"></style></head><body></body></html>'); page().close();
const start = DATA.library[0].items, first = Object.keys(DATA.designs);
if (first.length) open(first.includes(localStorage.uiStudio) ? localStorage.uiStudio : first.sort()[0]);
else open('my-page', { title: 'My page', nodes: ['Navigation', 'Hero', 'Three cards', 'Footer'].map(l => copy(start.find(i => i.label === l).node)) });
