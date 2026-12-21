const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');

const template = fs.readFileSync(path.join(__dirname, '../templates/layout_footer.html.tmpl'), 'utf8');
const script = template.match(/<script>\s*([\s\S]*?)<\/script>/)[1];

function setup() {
  function element() {
    const handlers = {};
    const classes = new Set(['hidden']);
    const attrs = {};
    const el = {
      handlers, attrs, children: [], dataset: {}, value: '',
      setAttribute(key, value) { attrs[key] = value; },
      getAttribute(key) { return attrs[key] || null; },
      removeAttribute(key) { delete attrs[key]; },
      addEventListener(name, fn) { handlers[name] = fn; },
      classList: {
        add(name) { classes.add(name); },
        remove(name) { classes.delete(name); },
        contains(name) { return classes.has(name); },
        toggle(name, enabled) { enabled ? classes.add(name) : classes.delete(name); },
      },
      appendChild(child) { el.children.push(child); },
      set innerHTML(value) { el.children = []; },
    };
    return el;
  }
  const input = element();
  input.form = {};
  input.id = 'card-search';
  const menu = element();
  const root = {
    querySelector(selector) {
      if (selector === '[data-card-autocomplete-input]') return input;
      if (selector === '[data-card-autocomplete-menu]') return menu;
      return null;
    },
    contains(target) { return target === input || target === menu; },
  };
  const timers = new Map();
  let timerID = 0;
  const requests = [];
  const document = {
    querySelectorAll() { return [root]; },
    createElement() { return element(); },
    addEventListener() {},
  };
  const window = {
    AbortController,
    setTimeout(fn, delay) {
      assert.equal(delay, 150);
      timers.set(++timerID, fn);
      return timerID;
    },
    clearTimeout(id) { timers.delete(id); },
  };
  vm.runInNewContext(script, {
    document, window,
    fetch(url, options) {
      return new Promise(resolve => requests.push({url, signal: options.signal, resolve}));
    },
  });
  return {
    input, menu, requests,
    type(value) { input.value = value; input.handlers.input(); },
    flushTimer() {
      for (const [id, fn] of timers) { timers.delete(id); fn(); }
    },
    escape() { input.handlers.keydown({key: 'Escape'}); },
  };
}

async function resolve(request, name, ok = true) {
  request.resolve({ok, json: async () => ({results: [{name, oracle_id: 'test'}]})});
  await new Promise(setImmediate);
}

test('fast typing makes only one autocomplete request', async () => {
  const s = setup();
  for (const value of ['li', 'lig', 'ligh', 'light', 'lightning']) s.type(value);
  assert.equal(s.requests.length, 0);
  s.flushTimer();
  assert.equal(s.requests.length, 1);
  assert.match(s.requests[0].url, /q=lightning&limit=8/);
  await resolve(s.requests[0], 'Lightning Bolt');
  assert.equal(s.menu.children[0].textContent, 'Lightning Bolt');
});

test('a new input aborts the previous request and ignores a stale failure', async () => {
  const s = setup();
  s.type('light');
  s.flushTimer();
  const old = s.requests[0];
  s.type('lightning');
  assert.equal(old.signal.aborted, true);
  s.flushTimer();
  await resolve(s.requests[1], 'Lightning Bolt');
  await resolve(old, 'ignored', false);
  assert.equal(s.menu.children[0].textContent, 'Lightning Bolt');
  assert.equal(s.input.attrs['aria-expanded'], 'true');
});

test('clearing or dismissing suggestions cancels scheduled and pending requests', async () => {
  const s = setup();
  s.type('light');
  s.escape();
  s.flushTimer();
  assert.equal(s.requests.length, 0);
  s.type('light');
  s.flushTimer();
  const pending = s.requests[0];
  s.type('l');
  assert.equal(pending.signal.aborted, true);
  await resolve(pending, 'Lightning Bolt');
  s.flushTimer();
  assert.equal(s.menu.children.length, 0);
  assert.equal(s.input.attrs['aria-expanded'], 'false');
  assert.equal(s.requests.length, 1);
});
