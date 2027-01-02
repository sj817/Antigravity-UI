const { chromium } = require('playwright')
const assert = require('node:assert/strict')
const moduleDir = (name) => require('path').dirname(require.resolve(name + '/package.json'))
;(async () => {
  const browser = await chromium.launch({ executablePath: process.env.CHROME_PATH })
  try {
    const p = await browser.newPage({ viewport: { width: 570, height: 550 } })
    p.setDefaultTimeout(5000)
    p.on('pageerror', (e) => {
      throw e
    })
    p.on('console', (m) => {
      if (m.type() === 'error') console.error(m.text())
    })
    await p.route('http://localhost/**', (r) =>
      r.fulfill({
        contentType: 'text/html',
        body: `<!doctype html><meta charset="utf-8"><style>body{margin:0;font:14px "Segoe UI";background:#fff;color:#232325}aside{background:#f9f9f9;width:256px;height:550px;display:flex;flex-direction:column}nav,footer{padding:9px;display:flex;align-items:center;justify-content:space-between}main{position:relative;flex:1;min-height:0}button{background:none;border:0;font:inherit;height:32px}footer button:first-child{width:100%;text-align:left}.agy-sidebar-row{padding:6px 8px;display:flex;justify-content:space-between;line-height:20px}small{opacity:.6}.inline-pill{position:absolute;left:294px;top:30px;background:#eee;padding:2px 4px;border-radius:6px;color:#0662aa}.shrink-0{width:18px;display:inline-block}</style><div id="root"></div><div data-testid="conversation-view"><span class="inline-pill" data-uri="file:///D:/Projects/demo"><span class="inline-flex shrink-0"></span>D:/Projects/demo</span></div>`,
      }),
    )
    await p.goto('http://localhost/c/a')
    for (const name of ['react', 'react-dom'])
      await p.addScriptTag({ path: moduleDir(name) + '/umd/' + name + '.production.min.js' })
    await p.evaluate(() => {
      const h = React.createElement,
        C = React.createContext()
      window.electronNative = { revealInFilePicker: (x) => (window.revealed = x) }
      Object.defineProperty(navigator, 'clipboard', { value: { writeText: (x) => (window.clip = x) } })
      const summaries = {}
      for (const [id, title, status] of [
        ['a', '3.0', 1],
        ['b', 'eslint', 2],
        ['c', '示例项目', 1],
      ]) {
        const time = { seconds: Date.now() / 1000 - 3600 }
        summaries[id] = {
          status,
          summary: title,
          annotations: { lastUserViewTime: time },
          trajectoryMetadata: { workspaceUris: ['file:///D:/Projects/' + id] },
          lastModifiedTime: time,
        }
      }
      summaries.c.annotations.pinned = true
      summaries.b.annotations.pinned = true
      summaries.d = { ...summaries.a, summary: '已归档', annotations: { pinned: true, archived: true } }
      const value = {
        store: { getState: () => ({ trajectorySummaries: { summaries } }) },
        core: {
          cloudCodeService: {
            retrieveUserQuotaSummary: () => ({
              response: {
                groups: ['Gemini Models', 'Claude and GPT models'].map((displayName, i) => ({
                  displayName,
                  buckets: ['Weekly Limit Remaining', 'Five Hour Limit Remaining'].map((name, j) => ({
                    displayName: name,
                    resetTime: i
                      ? j
                        ? undefined
                        : { seconds: 1 }
                      : { seconds: Math.floor(Date.now() / 1000) + (j ? 12000 : 183600) },
                    remaining: {
                      case: 'remainingFraction',
                      value: [
                        [0.71, 0.97],
                        [0.93, 1],
                      ][i][j],
                    },
                  })),
                })),
              },
            }),
          },
        },
      }
      window.quotaService = value.core.cloudCodeService
      class Boundary extends React.Component {
        static getDerivedStateFromError() {
          return { hasError: true }
        }
        render() {
          return this.state?.hasError ? 'failed' : this.props.children
        }
      }
      function Menu({ items, children }) {
        return h(
          'div',
          {
            onContextMenu: (e) => {
              e.preventDefault()
              window.entries = items()
            },
          },
          children,
        )
      }
      const Row = React.memo(function Row({ cascadeId: id }) {
        const ctx = React.useContext(C)
        const [open, setOpen] = React.useState(false)
        const ref = React.useRef([])
        function init() {
          if (!open) ReactDOM.flushSync(() => setOpen(true))
        }
        if (open && !ref.current.length)
          ref.current = [
            { id: 'rename', onClick: () => (window.renamed = id) },
            { id: 'copy', items: [{ id: 'copy-0' }] },
            { id: 'fork' },
            { id: 'archive' },
            {
              id: 'pin',
              onClick: () => {
                const a = summaries[id].annotations
                a.pinned = !a.pinned
              },
            },
          ]
        return h(
          Menu,
          {
            items: () => {
              init()
              return ref.current
            },
          },
          h(
            'div',
            {
              'data-testid': 'conversation-row-sidebar',
              'data-cascade-id': id,
              onContextMenuCapture: init,
              className: 'agy-sidebar-row',
            },
            ctx.store.getState().trajectorySummaries.summaries[id].summary,
            h('small', null, '1h'),
          ),
        )
      })
      const Sidebar = ({ items }) =>
        h('div', { 'data-testid': 'conversation-list-sidebar' }, h(Row, { cascadeId: 'a' }))
      const el = (type, id, ...args) => h(type, { 'data-testid': id }, ...args)
      ReactDOM.createRoot(document.querySelector('#root')).render(
        h(
          Boundary,
          null,
          h(
            C.Provider,
            { value },
            h(
              'aside',
              null,
              h('nav', null, 'Antigravity', el('button', 'sidebar-search-button', '⌕')),
              h(
                'main',
                null,
                h(Sidebar, {
                  items: ['c', 'b'].map((cascadeId) => ({ type: 'row', groupId: 'pinned', cascadeId })),
                }),
              ),
              h('footer', null, el('button', 'settings-button', '设置')),
            ),
          ),
        ),
      )
    })
    await p.waitForSelector('.agy-sidebar-row')
    await p.addScriptTag({ path: 'internal/manager/patch/ui.js' })
    await p.evaluate(() => agUi())
    await p.waitForSelector('.agu-empty-icon', { state: 'attached' })
    async function check(id) {
      for (let j = 0; j < 2; j++)
        await p.locator('.agy-sidebar-row[data-cascade-id="' + id + '"]:visible').click({ button: 'right' })
      const info = await p.evaluate(async () => {
        const sub = entries.find((x) => x.id === 'copy').items
        entries[0].onClick()
        await sub.find((x) => x.id === 'agu-path').onClick()
        await entries.find((x) => x.id === 'agu-open').onClick()
        return [entries.map((x) => x.id), sub.map((x) => x.id), renamed, clip, revealed]
      })
      assert.deepEqual(info, [
        ['rename', 'copy', 'agu-open', 'fork', 'archive', 'pin'],
        ['copy-0', 'agu-divider', 'agu-path', 'agu-relative', 'agu-reveal'],
        id,
        'D:\\Projects\\' + id,
        'file:///D:/Projects/' + id,
      ])
    }
    await check('a')
    await p.keyboard.press('Control+Alt+u')
    const visible = () =>
      p
        .locator('.agu-list .agy-sidebar-row:visible')
        .evaluateAll((nodes) => nodes.map((n) => n.dataset.cascadeId))
    const header = p.locator('.agu-head').first()
    assert.equal(await header.getAttribute('aria-label'), '已固定')
    assert.deepEqual(await visible(), ['c', 'b', 'a'])
    await check('b')
    await header.click()
    assert.deepEqual(await visible(), ['a'])
    await header.click()
    await check('c')
    await p.evaluate(() => entries.find((item) => item.id === 'pin').onClick())
    await p.waitForFunction(() => document.querySelector('.agu-head small')?.textContent === '1')
    assert.deepEqual(await visible(), ['b', 'a', 'c'])
    await check('b')
    await p.evaluate(() => entries.find((item) => item.id === 'pin').onClick())
    await p.waitForFunction(
      () => document.querySelector('.agu-head')?.getAttribute('aria-label') === '进行中',
    )
    assert.deepEqual(await visible(), ['b', 'a', 'c'])
    await check('c')
    await p.evaluate(() => entries.find((item) => item.id === 'pin').onClick())
    await p.waitForFunction(
      () => document.querySelector('.agu-head')?.getAttribute('aria-label') === '已固定',
    )
    assert.deepEqual(await visible(), ['c', 'b', 'a'])
    await check('c')
    console.log('PASS pin, unpin, native ordering, collapse, no duplicates, exclude archives')
    const meter = p.locator('.agu-quota-trigger')
    const settings = p.locator('[data-testid="settings-button"]')
    await settings.evaluate((el) => {
      window.settingsEvents = []
      for (const type of ['mouseenter', 'pointerdown', 'click', 'focus'])
        el.addEventListener(type, () => settingsEvents.push(type))
    })
    for (const w of [256, 192, 310, 256]) {
      await p.locator('aside').evaluate((el, w) => (el.style.width = w + 'px'), w)
      await p.evaluate(
        () => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(() => resolve()))),
      )
      const a = await meter.boundingBox(),
        b = await settings.boundingBox()
      assert.equal(a.width, 28)
      assert.equal((await meter.locator('svg').boundingBox()).width, 24)
      assert.ok(a.x >= b.x + b.width + 4 && a.x + a.width <= w)
    }
    await meter.hover({ position: { x: 14, y: 4 } })
    assert.equal(await settings.evaluate((el) => el.matches(':hover')), false)
    assert.deepEqual(
      await meter
        .locator('.agu-arc')
        .evaluateAll((nodes) => nodes.map((n) => n.getAttribute('stroke-dashoffset'))),
      ['3', '29'],
    )
    await meter.click()
    assert.deepEqual(await p.evaluate(() => settingsEvents), [])
    await p.mouse.move(500, 420)
    await p.waitForSelector('.agu-line')
    for (const [width, sidebar] of [
      [570, 256],
      [570, 310],
      [570, 114],
      [340, 310],
      [570, 256],
    ]) {
      await p.setViewportSize({ width, height: 550 })
      await p.locator('aside').evaluate((el, w) => (el.style.width = w + 'px'), sidebar)
      await p.evaluate(
        () => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(() => done()))),
      )
      const q = await meter.boundingBox(),
        box = await p.locator('.agu-quota').boundingBox()
      assert.equal(box.x, Math.max(6, Math.min(q.x + (q.width - box.width) / 2, width - box.width - 6)))
      assert.equal(box.y + box.height, q.y - 7)
    }
    console.log('PASS centered footer, sidebar resizing and both viewport edges')
    await p.waitForTimeout(450)
    await p.screenshot({ path: '.local/previews/preview.png' })
    await p.screenshot({ path: '.local/previews/meter.png', clip: { x: 0, y: 508, width: 256, height: 42 } })
    const rows = p.locator('.agu-line'),
      tip = p.locator('.agu-reset')
    await rows.first().hover()
    assert.equal(await tip.count(), 0)
    assert.equal(
      await rows.first().evaluate((el) => getComputedStyle(el).backgroundColor),
      'rgb(241, 242, 243)',
    )
    assert.equal(await tip.innerText(), '3 小时 20 分钟后重置')
    const panel = await p.locator('.agu-quota').boundingBox()
    assert.ok((await tip.boundingBox()).x > panel.x + panel.width)
    await p.waitForTimeout(200)
    const bubble = await tip.boundingBox(),
      line = await rows.first().boundingBox()
    assert.equal(bubble.height, 30)
    assert.equal(line.height, 31)
    assert.equal(bubble.x - panel.x - panel.width, 8)
    assert.ok(Math.abs(bubble.y + 15 - line.y - 15.5) <= 0.5)
    await p.screenshot({
      path: '.local/previews/quota-preview.png',
      clip: { x: 0, y: panel.y - 5, width: 570, height: panel.height + 12 },
    })
    await p.keyboard.press('Escape')
    await meter.click()
    await rows.first().hover()
    await p.waitForTimeout(60)
    await rows.nth(1).hover()
    await p.waitForTimeout(100)
    assert.equal(await tip.count(), 0)
    await rows.nth(1).hover()
    assert.equal(await tip.innerText(), '2 天 3 小时后重置')
    await rows.nth(2).hover()
    await p.waitForTimeout(430)
    assert.equal(await tip.count(), 0)
    assert.equal(await rows.nth(2).getAttribute('data-active'), '')
    await rows.nth(3).hover()
    assert.equal(await tip.innerText(), '已到重置时间，请刷新额度')
    await p.mouse.move(520, 400)
    assert.equal(await tip.count(), 0)
    await rows.first().focus()
    await p.keyboard.press('ArrowDown')
    assert.equal(await tip.innerText(), '2 天 3 小时后重置')
    await p.keyboard.press('Escape')
    assert.equal(await tip.count(), 0)
    console.log('PASS quota reset tooltips')
    await meter.click()
    await p.evaluate(() => {
      const original = quotaService.retrieveUserQuotaSummary
      window.quotaCase = 'both'
      quotaService.retrieveUserQuotaSummary = () => {
        if (window.quotaCase === 'error') throw Error('offline')
        if (window.quotaCase === 'empty') return { response: { groups: [] } }
        const data = original()
        if (window.quotaCase === 'both') return data
        const group = data.response.groups[0]
        const bucket = group.buckets[window.quotaCase === 'weekly' ? 0 : 1]
        if (window.quotaCase === 'zero') bucket.remaining.value = 0
        group.buckets = [null, { remaining: { case: 'remainingFraction', value: NaN } }, bucket]
        data.response.groups = [{ buckets: [] }, group]
        return data
      }
    })
    async function change(kind, mode, count) {
      await p.evaluate((k) => (window.quotaCase = k), kind)
      const refresh = p.getByRole('button', { name: '刷新额度' })
      await refresh.click()
      await p.waitForSelector('.agu-foot button:last-child:enabled')
      assert.equal(await meter.getAttribute('data-mode'), mode)
      assert.equal(await rows.count(), count)
    }
    await change('weekly', 'single', 1)
    assert.equal(await rows.first().textContent(), '每周限额剩余 71%')
    assert.equal(await meter.locator('.agu-arc').getAttribute('stroke-dashoffset'), '29')
    assert.ok((await meter.locator('.agu-arc').getAttribute('d')).includes('28.5 A'))
    await change('hour', 'single', 1)
    assert.equal(await rows.first().textContent(), '5 小时用量上限剩余 97%')
    await change('zero', 'single', 1)
    assert.equal(await rows.first().textContent(), '5 小时用量上限剩余 0%')
    await change('error', 'single', 1)
    assert.equal(await p.locator('.agu-foot small').innerText(), '缓存数据')
    await change('empty', 'empty', 0)
    assert.equal(await meter.locator('.agu-arc').count(), 0)
    assert.equal(await p.locator('.agu-quota section').textContent(), '暂无额度数据')
    await p.evaluate(() => {
      window.quotaCase = 'both'
      const t = Date.now()
      Date.now = () => t + 62000
    })
    await p.waitForSelector('.agu-quota-trigger[data-mode="dual"]')
    assert.equal(await rows.count(), 4)
    assert.equal(await meter.locator('.agu-arc').count(), 2)
    await p.keyboard.press('Escape')
    console.log('PASS weekly only, hourly only, zero, failed request cache, empty, automatic recovery')
    await p.keyboard.press('Control+Alt+u')
    await settings.click()
    assert.ok((await p.evaluate(() => settingsEvents)).includes('click'))
    await check('a')
    await p.evaluate(() => {
      const panel = document.createElement('div')
      panel.dataset.testid = 'settings-sidebar'
      document.body.append(panel)
    })
    await p.locator('#agu-remove').waitFor()
    await p.waitForTimeout(1150)
    assert.equal(await p.locator('[data-testid="settings-sidebar"] #agu-guard').count(), 1)
    assert.equal(await p.locator('[data-testid="settings-sidebar"] #agu-remove').count(), 1)
    console.log('PASS settings guard & uninstall entries')
    console.log(
      'PASS React native callbacks, non-mounted conversation, submenus, group toggle, quota card, link spacing',
    )
  } finally {
    await browser.close()
  }
})()
