import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import puppeteer from 'puppeteer-core';
import { preview } from 'vite';

const server = await preview({ preview: { host: '127.0.0.1', port: 14173, strictPort: true } });
let browser;
try {
  browser = await puppeteer.launch({
    browser: 'firefox', headless: true,
    executablePath: execFileSync('which', ['firefox'], { encoding: 'utf8' }).trim(),
  });
  const page = await browser.newPage();
  await page.setViewport({width:1440,height:900});
  page.setDefaultTimeout(10000);
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  const visible = text => page.waitForFunction(s => document.body.innerText.toLowerCase().includes(s.toLowerCase()), {}, text);
  const click = async text => {
    const button = await page.waitForFunction(s => [...document.querySelectorAll('button, aside a')]
      .find(b => b.offsetWidth && b.textContent.includes(s)), {}, text);
    await button.asElement().click();
  };
  await page.goto('http://127.0.0.1:14173/');
  await visible('LIVE · MEASURED');
  await click('Operators');
  await visible('op-3');
  await click('Feeds');
  await click('BTC/USD');
  await visible('V2 attestation digest');
  await click('Attestations');
  await page.waitForSelector('tbody tr');
  const feed = await page.$eval('tbody tr td:nth-child(2)', el => el.innerText);
  await page.click('tbody tr');
  await visible('Certificate (base64)');
  await visible(feed);
  assert.equal(await page.$$eval('button', buttons => buttons.some(b => b.textContent.trim() === 'Developers')), false);
  await click("API & SDK");
  assert.equal(new URL(page.url()).hash, '#/docs/sdk/typescript');
  await visible("@vdi-protocol/aztec-sdk");
  await visible("Reusing a round");
  await click("Aztec integration");
  await click("Aztec consumer");
  await visible("Shared rounds");
  await click("Docs");
  await visible("What is VDI?");
  await click("About");
  await visible("Anyone can reuse the current signed round");
  assert.deepEqual(errors, []);
  console.log('Firefox: live overview, operators, BTC/USD and certificate detail, SDK, consumer and About passed');
} finally {
  await browser?.close();
  server.httpServer.close();
}
