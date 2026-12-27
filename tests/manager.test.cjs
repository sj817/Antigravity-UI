const { chromium } = require('playwright')
const { spawn, execFileSync } = require('node:child_process')
const fs = require('node:fs'),
  path = require('node:path'),
  os = require('node:os'),
  assert = require('node:assert/strict')
const exe = path.resolve(process.env.AG_MANAGER || '.local/manager-test.exe')
const apps = JSON.parse(execFileSync(exe, ['-action', 'scan'], { encoding: 'utf8' }))
const app = apps.find((a) => a.Remove || a.Install)
assert(app)
const root = fs.mkdtempSync(path.join(os.tmpdir(), 'ag-ui 目录-'))
const file = path.join(root, 'resources', 'app.asar')
fs.mkdirSync(path.dirname(file))
fs.writeFileSync(path.join(root, 'Antigravity.exe'), '')
const source = path.join(app.Root, 'resources', 'app.asar')
const receipt =
  source +
  '.ag-ui-' +
  require('crypto').createHash('sha256').update(fs.readFileSync(source)).digest('hex') +
  '.txt'
const original =
  process.env.AG_ORIGINAL ||
  (app.Remove
    ? fs.existsSync(receipt)
      ? source + '.ag-ui-' + fs.readFileSync(receipt, 'utf8') + '.bak'
      : source + '.ag-ui-original'
    : source)
fs.copyFileSync(original, file)
const service = spawn(exe, ['-no-open', '-app', root], { windowsHide: true })
;(async () => {
  const url = await new Promise((resolve) => service.stdout.once('data', (d) => resolve(d.toString().trim())))
  const browser = await chromium.launch({ executablePath: process.env.CHROME_PATH })
  try {
    const p = await browser.newPage({ viewport: { width: 980, height: 760 } })
    p.setDefaultTimeout(30000)
    p.on('pageerror', (e) => console.log(e.message))
    await p.goto(url)
    await p.waitForSelector('#scan:enabled')
    console.log(await p.locator('section').count(), await p.locator('#message').textContent())
    const target = p.locator('section').filter({ hasText: path.basename(root) })
    await target.getByRole('button', { name: '一键安装' }).click()
    await p.getByText('安装完成，校验通过。').waitFor()
    assert(!fs.readFileSync(original).equals(fs.readFileSync(file)))
    assert(fs.readFileSync(file).includes('/* ag-ui:managed-v1 */'))
    await target.getByRole('button', { name: '一键卸载' }).click()
    await p.getByText('已卸载界面补丁。').waitFor()
    assert(fs.readFileSync(original).equals(fs.readFileSync(file)))
    await target.getByRole('button', { name: '一键安装' }).click()
    await p.getByText('安装完成，校验通过。').waitFor()
    const helper = fs.readdirSync(path.dirname(file)).find((n) => /^AG-UI-[a-f0-9]{64}\.exe$/.test(n))
    assert(helper)
    const buf = fs.readFileSync(file),
      base = 8 + buf.readUInt32LE(4)
    const files = JSON.parse(buf.toString('utf8', 16, 16 + buf.readUInt32LE(12))).files.dist.files
    for (const name of ['main.js', 'preload.js']) {
      const f = files[name],
        start = base + Number(f.offset)
      const script = buf.toString('utf8', start, start + f.size)
      new Function(script)
      assert(script.includes('ag-ui:remove'))
    }
    execFileSync(path.join(path.dirname(file), helper), ['-action', 'desktop-remove', '-app', root], {
      windowsHide: true,
      timeout: 20000,
    })
    assert(fs.readFileSync(original).equals(fs.readFileSync(file)))
    console.log('PASS desktop uninstall and verified backup')
    if (process.env.AG_TEST_LEGACY) {
      fs.copyFileSync(source, file)
      fs.copyFileSync(original, file + '.ag-ui-original')
      await p.locator('#scan').click()
      await target.getByRole('button', { name: '更新补丁' }).click()
      await p.getByText('安装完成，校验通过。').waitFor()
      await target.getByRole('button', { name: '一键卸载' }).click()
      await p.getByText('已卸载界面补丁。').waitFor()
      assert(fs.readFileSync(original).equals(fs.readFileSync(file)))
      console.log('PASS legacy upgrade and exact restore')
    }
    await p.locator('#scan').click()
    await p.waitForSelector('#scan:enabled')
    await p.evaluate(() => {
      document.querySelector('section').remove()
      document
        .querySelectorAll('.path')
        .forEach((e) => (e.textContent = e.textContent.replace(/Users\\[^\\]+/, 'Users\\User')))
    })
    await p.screenshot({ path: '.local/previews/manager-preview.png' })
    await p.locator('#close').click()
    console.log('PASS manager install, restore and scan')
  } finally {
    await browser.close()
  }
})().finally(() => {
  service.kill()
  assert.equal(path.dirname(path.resolve(root)), path.resolve(os.tmpdir()))
  assert(path.basename(root).startsWith('ag-ui 目录-'))
  fs.rmSync(root, { recursive: true, force: true })
})
