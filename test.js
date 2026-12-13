import { chromium } from "playwright";
import assert from "node:assert/strict";
import { spawn, execFileSync } from "node:child_process";
import { mkdtempSync } from "node:fs";
const dir = mkdtempSync("/tmp/every-test-"),
  key = "test-key-for-local-only";
execFileSync("go", ["build", "-o", dir + "/every", "."]);
const server = spawn(dir + "/every", [], {
  env: {
    ...process.env,
    EVERY_CODE: key,
    ADDR: "127.0.0.1:18874",
    DB_PATH: dir + "/test.db",
  },
  stdio: "inherit",
});
for (let i = 0; i < 100; i++) {
  try {
    if ((await fetch("http://127.0.0.1:18874/api")).status === 401) break;
  } catch {}
  await new Promise((r) => setTimeout(r, 200));
}
const browser = await chromium.launch();
try {
  const page = await browser.newPage({
    viewport: { width: 390, height: 844 },
    hasTouch: true,
  });
  page.on("pageerror", (e) => console.error(e));
  page.setDefaultTimeout(15000);
  await page.goto("http://127.0.0.1:18874");
  await page.fill(".login input", key);
  await page.click(".primary");
  const log = async (name) => {
    await page.fill("footer input", name);
    await page.click(".send");
  };
  await log("Water plants");
  await page.click("text=Undo");
  await log("Water plants");
  await page.click("nav button:nth-child(2)");
  await page.click(".name");
  for (const n of [7, 14]) {
    await page.fill(
      'input[aria-label="Completion date"]',
      new Date(Date.now() - 86400000 * n).toISOString().slice(0, 10),
    );
    await page.getByText("Add", { exact: true }).click();
  }
  await page.getByText("Save", { exact: true }).click();
  await page.waitForSelector("text=Every 7 days");
  await page.waitForFunction(() => !JSON.parse(localStorage.everyData).dirty);
  await page.evaluate(() => navigator.serviceWorker.ready.then(() => true));
  await page.context().setOffline(true);
  await page.reload();
  await log("Haircut");
  await page.waitForSelector("text=Sync pending");
  await page.context().setOffline(false);
  await page.waitForFunction(() => !JSON.parse(localStorage.everyData).dirty);
  const res = await fetch("http://127.0.0.1:18874/api", {
    headers: { Authorization: "Bearer " + key },
  });
  assert.equal((await res.json()).Tasks.length, 2);
  await page.fill("footer input", "pla");
  assert.equal(await page.locator(".name").count(), 1);
  assert.equal(
    await page.evaluate(() => document.documentElement.scrollWidth),
    390,
  );
  await page.click('[aria-label="Settings"]');
  await page.fill("input[type=time]", "10:30");
  await page.getByText("Save", { exact: true }).click();
  await page.waitForFunction(
    () =>
      !JSON.parse(localStorage.everyData).dirty &&
      JSON.parse(localStorage.everyData).data.Clock === "10:30",
  );
  await page.click(".name");
  await page.selectOption("select", "fixed");
  await page.fill("input[type=number] >> nth=0", "28");
  await page.fill("input[type=number] >> nth=1", "7");
  await page.getByText("Save", { exact: true }).click();
  await page.waitForSelector("text=Every 28 days");
  await page.waitForFunction(() => !JSON.parse(localStorage.everyData).dirty);
  console.log("Settings, fixed schedule and advance controls passed");
  console.log(
    "Mobile logging, undo, history editing, learning, offline reload, sync and search passed",
  );
} finally {
  server.kill();
  await browser.close();
}
