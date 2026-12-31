import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import puppeteer from 'puppeteer-core';
import { preview } from 'vite';

const server = await preview({ preview: { host: '127.0.0.1', port: 14174, strictPort: true } });
let browser;
try {
  browser = await puppeteer.launch({
    browser: 'firefox', headless: true,
    executablePath: execFileSync('which', ['firefox'], { encoding: 'utf8' }).trim(),
  });
  const page = await browser.newPage();
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  await page.goto('http://127.0.0.1:14174/#/docs/start');
  await page.waitForSelector('article h1');
  await page.$$eval('aside > div > div > button', buttons => {
    for (const button of buttons) if (!button.nextElementSibling) button.click();
  });
  const guides = await page.$$eval('aside a', links => links.map(a => [a.href, a.textContent]));
  assert.ok(guides.length >= 38);
  for (const width of [1440, 390]) {
    await page.setViewport({ width, height: 900 });
    for (const [url, title] of guides) {
      await page.goto(url);
      await page.waitForFunction(t => document.querySelector('article h1')?.textContent === t, {}, title);
      assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), title);
    }
  }
  assert.deepEqual(errors, []);
  console.log('Firefox: ' + guides.length + ' guides passed at desktop and mobile widths');
} finally {
  await browser?.close();
  await server.close();
}
