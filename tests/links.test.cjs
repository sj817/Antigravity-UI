const { chromium } = require('playwright')
const assert = require('node:assert/strict')
;(async () => {
  const browser = await chromium.launch({ executablePath: process.env.CHROME_PATH })
  try {
    const p = await browser.newPage()
    p.on('pageerror', (e) => {
      throw e
    })
    await p.route('http://localhost/**', (r) =>
      r.fulfill({
        contentType: 'text/html',
        body: '<button data-testid="sidebar-search-button"></button><div data-testid="conversation-list-sidebar"><div data-cascade-id="a"></div></div><button data-testid="settings-button"></button><div data-testid="conversation-view" data-cascade-id="a"><span data-uri="file:///D%3A/test/foo%20bar/%E6%96%87.md#L9"><b>file</b></span> <span data-uri="file:///D:/test/dir">dir</span> <a href="https://example.org/" onclick="native++;return false">web</a></div>',
      }),
    )
    await p.goto('http://localhost/c/a')
    await p.evaluate(() => {
      window.native = 0
      window.electronNative = {
        openExternal: (x) => (window.opened = x),
        revealInFilePicker: (x) => (window.revealed = x),
      }
      Object.defineProperty(navigator, 'clipboard', { value: { writeText: (x) => (window.clip = x) } })
      const state = {
        trajectorySummaries: {
          summaries: {
            a: {
              summary: 'A',
              trajectoryMetadata: { workspaceUris: ['file:///D:/test'] },
              lastModifiedTime: { seconds: Date.now() / 1000 },
            },
            b: { status: 2, summary: 'B' },
            c: { summary: 'C', waitingSteps: [{}] },
            d: { annotations: { archived: true }, summary: 'D' },
          },
        },
      }
      document.querySelector('[data-cascade-id]').__reactFiber$mock = {
        memoizedProps: {
          value: {
            store: { getState: () => state },
            core: {
              cloudCodeService: {
                retrieveUserQuotaSummary: () => ({
                  response: {
                    groups: [
                      {
                        buckets: [
                          {
                            displayName: 'Weekly Limit Remaining',
                            remaining: { case: 'remainingFraction', value: 0.74 },
                          },
                          {
                            displayName: 'Five Hour Limit Remaining',
                            remaining: { case: 'remainingFraction', value: 0.87 },
                          },
                        ],
                      },
                    ],
                  },
                }),
              },
            },
          },
        },
      }
    })
    await p.addScriptTag({ path: 'internal/manager/patch/ui.js' })
    await p.evaluate(() => agUi())
    const right = async (sel, i) => {
      await p.locator(sel).click({ button: 'right' })
      await p.locator('.agu-item').nth(i).click()
    }
    await right('b', 0)
    assert.equal(await p.evaluate(() => clip), 'D:\\test\\foo bar\\文.md')
    await right('b', 1)
    assert.equal(await p.evaluate(() => clip), 'foo bar\\文.md')
    await right('span:has-text("dir")', 2)
    assert.equal(await p.evaluate(() => revealed), 'file:///D:/test/dir')
    await p.click('a')
    await p.click('a', { modifiers: ['Control'] })
    assert.deepEqual(await p.evaluate(() => [native, opened]), [1, 'https://example.org/'])
    await p.keyboard.press('Control+Alt+u')
    assert.deepEqual(await p.locator('.agu-row span').allTextContents(), ['C', 'B', 'A'])
    await p.keyboard.press('Control+Alt+u')
    assert.equal(await p.locator('.agu-row').count(), 0)
    await p.locator('.agu-btn').last().hover()
    await p.waitForSelector('.agu-quota:has-text("74%")', { timeout: 1500 })
    assert.deepEqual(await p.locator('.agu-line').allTextContents(), [
      '5 小时用量上限剩余 87%',
      '每周限额剩余 74%',
    ])
    // Initialize again in a fresh document so the platform flag is captured at mount.
    await p.reload()
    await p.evaluate(() => {
      Object.defineProperty(navigator, 'platform', { value: 'MacIntel' })
      window.electronNative = {
        openExternal: (x) => (window.opened = x),
        revealInFilePicker: (x) => (window.revealed = x),
      }
      Object.defineProperty(navigator, 'clipboard', { value: { writeText: (x) => (window.clip = x) } })
      const row = document.querySelector('[data-cascade-id]')
      row.__reactFiber$mock = {
        memoizedProps: {
          value: {
            store: {
              getState: () => ({
                trajectorySummaries: {
                  summaries: { a: { trajectoryMetadata: { workspaceUris: ['file:///Users/demo/Project'] } } },
                },
              }),
            },
          },
        },
      }
      document.querySelector('b').parentElement.dataset.uri =
        'file:///Users/demo/Project/Notes%20A/%E6%96%87.md#L9'
    })
    await p.addScriptTag({ path: 'internal/manager/patch/ui.js' })
    await p.evaluate(() => agUi())
    await right('b', 0)
    assert.equal(await p.evaluate(() => clip), '/Users/demo/Project/Notes A/文.md')
    await right('b', 1)
    assert.equal(await p.evaluate(() => clip), 'Notes A/文.md')
    await right('b', 2)
    assert.equal(await p.evaluate(() => revealed), 'file:///Users/demo/Project/Notes%20A/%E6%96%87.md')
    await p.click('a', { modifiers: ['Meta'] })
    assert.equal(await p.evaluate(() => opened), 'https://example.org/')
    console.log('PASS links, clipboard, Explorer, native click, Ctrl+click, activity groups, shortcut, quota')
  } finally {
    await browser.close()
  }
})()
