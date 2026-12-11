// Records the interactive demos of the help page with openshowcase, from demos/<id>.flow.json, and
// exports them to public/demos/. Run it on a fresh demo box served on localhost:8000
// (go run . migrate:fresh --seed): the flows really book, sell and publish.
//   npm run help:demos               every demo
//   npm run help:demos -- boutique   only these
import { execFileSync } from 'node:child_process';
import { mkdirSync } from 'node:fs';
import { createRequire } from 'node:module';
import { homedir } from 'node:os';
import { join } from 'node:path';

const { chromium } = createRequire(import.meta.url)('playwright');

const base = 'http://localhost:8000';
const recordings = 'storage/framework/demos';
// Who plays each demo, in an order that keeps the demo box consistent (the member books before the
// desk signs her up to another class).
const demos = {
    reserver: 'adherent@demo.fr',
    perfs: 'adherent@demo.fr',
    inscrire: 'gerant@demo.fr',
    planning: 'gerant@demo.fr',
    presences: 'coach@demo.fr',
    boutique: 'gerant@demo.fr',
    communication: 'gerant@demo.fr',
};

const only = process.argv.slice(2);
const chosen = Object.entries(demos).filter(([id]) => only.length === 0 || only.includes(id));
const profile = (email) => join(homedir(), '.openshowcase', 'profiles', email.split('@')[0]);

// One signed-in browser profile per account: the recorder starts every run from it.
for (const email of new Set(chosen.map(([, email]) => email))) {
    const context = await chromium.launchPersistentContext(profile(email), { channel: 'chromium', headless: true });
    const page = context.pages()[0] ?? (await context.newPage());
    await page.goto(base + '/connexion');
    if (page.url().includes('/connexion')) {
        await page.fill('input[type=email]', email);
        await page.fill('input[type=password]', process.env.DEMO_PASSWORD ?? 'demo1234');
        await Promise.all([
            page.waitForURL((url) => !url.pathname.startsWith('/connexion')),
            page.press('input[type=password]', 'Enter'),
        ]);
    }
    await context.close();
}

mkdirSync(recordings, { recursive: true });
const osr = (...args) => execFileSync('npx', ['openshowcase-recorder', ...args], { stdio: 'inherit' });
for (const [id, email] of chosen) {
    const recording = `${recordings}/${id}.osrec`;
    osr('record', `demos/${id}.flow.json`, '--profile', profile(email), '--out', recording);
    osr('export', recording, '--out', `public/demos/${id}.openshowcase`);
}
