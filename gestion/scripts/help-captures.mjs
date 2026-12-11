// Takes the screenshots of the help page from the demo box (go run . migrate:fresh --seed),
// served on APP_URL: npm run help:captures
import { createRequire } from 'node:module';

// Through require, so that a Playwright installed globally (NODE_PATH) is found too.
const { chromium, devices } = createRequire(import.meta.url)('playwright');

const base = process.env.APP_URL ?? 'http://localhost:8000';
const out = new URL('../public/aide/', import.meta.url).pathname;

// first: open the first link to this path on the page, for pages whose id the seed decides.
const accounts = [
    {
        email: 'gerant@demo.fr',
        context: { viewport: { width: 1280, height: 800 } },
        shots: [
            ['inscrire-1', '/adherents'],
            ['inscrire-2', '/adherents/6'],
            ['planning-1', '/planning'],
            ['planning-2', '/planning', { first: '/cours/' }],
            ['presences-1', '/checkin/affiche'],
            ['paiements-1', '/paiements'],
            ['factures-1', '/factures'],
            ['boutique-1', '/boutique'],
            ['prospects-1', '/prospects'],
            ['communication-1', '/emails'],
            ['communication-2', '/feed'],
            ['programmation-1', '/programmation'],
            ['statistiques-1', '/statistiques'],
            ['statistiques-2', '/'],
            ['parametres-1', '/parametres/fonctionnalites'],
            ['rgpd-1', '/historique'],
        ],
    },
    {
        email: 'coach@demo.fr',
        context: { viewport: { width: 1280, height: 800 } },
        shots: [['heures-1', '/heures']],
    },
    {
        email: 'adherent@demo.fr',
        context: devices['iPhone 13'],
        shots: [
            ['reserver-1', '/espace'],
            ['reserver-2', '/espace', { first: '/espace/cours/' }],
            ['pointer-1', '/espace/checkin'],
            ['acheter-1', '/espace/formules'],
            ['perfs-1', '/espace/performances'],
            ['actus-1', '/espace/actus'],
            ['compte-1', '/espace/compte'],
        ],
    },
];

const browser = await chromium.launch();
let failed = 0;
for (const account of accounts) {
    const context = await browser.newContext({
        ...account.context,
        deviceScaleFactor: 1,
        locale: 'fr-FR',
        timezoneId: 'Europe/Paris',
    });
    const page = await context.newPage();
    await page.goto(base + '/connexion');
    await page.fill('input[type=email]', account.email);
    await page.fill('input[type=password]', process.env.DEMO_PASSWORD ?? 'demo1234');
    await Promise.all([
        page.waitForURL((url) => !url.pathname.startsWith('/connexion')),
        page.press('input[type=password]', 'Enter'),
    ]);

    for (const [name, path, how] of account.shots) {
        const response = await page.goto(base + path, { waitUntil: 'networkidle' });
        if (how?.first) {
            await page.locator(`a[href^="${how.first}"]:visible`).first().click();
            await page.waitForURL((url) => url.pathname.startsWith(how.first));
            await page.waitForLoadState('networkidle');
        }
        if (!response?.ok()) {
            console.error(`${name}: ${path} answered ${response?.status()}`);
            failed++;
            continue;
        }
        await page.screenshot({ path: `${out}${name}.jpg`, type: 'jpeg', quality: 70 });
        console.log(`${name}.jpg`);
    }
    await context.close();
}
await browser.close();
process.exit(failed ? 1 : 0);
