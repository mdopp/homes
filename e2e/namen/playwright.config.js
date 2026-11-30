// A name's whole way (Namen-Entwurf part 3, owner 2026-11-30 „Mach das“): a real Android's contacts
// provider (an emulator, driven through adb: telefon.js), cmd/homesdemo with its contacts in a real
// Radicale (-radicale), and the guest's form and the owner's decision in a browser. Run by
// mdopp/homes-android's namen-e2e workflow (e2e/namen_weg.sh starts all of it); not by this repo's e2e
// job. One worker: one phone, one book.
const { defineConfig, devices } = require('@playwright/test');

module.exports = defineConfig({
  testDir: '.',
  workers: 1,
  timeout: 180_000,
  retries: 0,
  reporter: [['list'], ['json', { outputFile: process.env.NAMEN_AUS ? `${process.env.NAMEN_AUS}/bericht.json` : 'namen-aus/bericht.json' }]],
  use: {
    ...devices['Pixel 7'],
    baseURL: process.env.HOMES_URL || 'http://127.0.0.1:8651',
    locale: 'de-DE',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
});
