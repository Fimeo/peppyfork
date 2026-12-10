import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';

import MemberPicker, { type MemberOption } from '@/components/MemberPicker';
import AppLayout from '@/layouts/AppLayout';
import { dateTime, euros, fullName, paymentStatusLabel, saleMethodLabel } from '@/lib/format';
import type { Product, Sale, SharedProps, StockMovement } from '@/lib/types';
import { Badge, Card, Empty, Field, Icon, Modal, PageHeader, Stat, statusTone } from '@/lib/ui';
import { ask } from '@/lib/confirm';

interface Props {
    products: Product[];
    archived: Product[];
    sales: Sale[];
    movements: StockMovement[];
    summary: { month_cents: number; month_margin: number; month_sales: number; stock_value: number };
}

const reasons: Record<string, string> = {
    purchase: 'Réception',
    sale: 'Vente',
    adjust: 'Inventaire',
    loss: 'Perte / casse',
    return: 'Retour',
    sale_cancel: 'Vente annulée',
};

export default function ShopIndex({ products, archived, sales, movements, summary }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const isAdmin = auth.user!.is_admin;
    const [tab, setTab] = useState<'pos' | 'stock' | 'sales' | 'moves'>('pos');
    const [cart, setCart] = useState<Record<number, number>>({});
    const [checkout, setCheckout] = useState(false);
    const [editing, setEditing] = useState<Product | 'new' | null>(null);
    const [moving, setMoving] = useState<Product | null>(null);
    const [assigning, setAssigning] = useState<Sale | null>(null);
    const low = (p: Product) => p.track_stock && p.stock <= p.low_stock_threshold;

    const available = products.filter((p) => p.active);
    const limit = (p: Product) => (p.track_stock ? Math.min(p.stock, 999) : 999);
    // The cart outlives page reloads: a product taken off sale or sold out meanwhile leaves it.
    const lines = Object.entries(cart)
        .map(([id, qty]) => {
            const product = available.find((p) => p.id === Number(id));
            return { product: product!, qty: product ? Math.min(qty, limit(product)) : 0 };
        })
        .filter((l) => l.product && l.qty > 0);
    const total = lines.reduce((s, l) => s + l.qty * l.product.price_cents, 0);
    const add = (p: Product, delta = 1) => setCart((c) => ({ ...c, [p.id]: Math.max(0, Math.min(limit(p), (c[p.id] ?? 0) + delta)) }));
    const categories = [...new Set(available.map((p) => p.category || 'Autres'))];

    const tabs = [
        ['pos', 'Caisse'],
        ['stock', 'Produits & stock'],
        ['sales', 'Ventes'],
        ['moves', 'Mouvements'],
    ] as const;

    return (
        <AppLayout title="Boutique">
            <PageHeader
                title="Boutique & stock"
                actions={
                    isAdmin && (
                        <button className="btn" onClick={() => setEditing('new')}>
                            <Icon name="plus" className="size-4" /> Produit
                        </button>
                    )
                }
            />
            {isAdmin && (
                <div className="mb-4 grid grid-cols-2 gap-3 lg:grid-cols-4">
                    <Stat label="Ventes du mois" value={euros(summary.month_cents)} hint={`${summary.month_sales} vente(s)`} tone="volt" />
                    <Stat label="Marge du mois" value={euros(summary.month_margin)} />
                    <Stat label="Valeur du stock" value={euros(summary.stock_value)} hint="au prix d'achat" />
                    <Stat label="Stock bas" value={products.filter((p) => p.active && low(p)).length} tone="warn" />
                </div>
            )}
            <nav className="mb-4 flex gap-1 overflow-x-auto border-b border-line">
                {tabs.map(([key, label]) => (
                    <button key={key} onClick={() => setTab(key)} className={`-mb-px border-b-2 px-3 py-2 text-sm font-semibold whitespace-nowrap ${tab === key ? 'border-volt-text' : 'border-transparent text-muted'}`}>
                        {label}
                    </button>
                ))}
            </nav>

            {tab === 'pos' && (
                <div className="grid grid-cols-1 gap-5 lg:grid-cols-3">
                    <div className="space-y-5 lg:col-span-2">
                        {categories.map((cat) => (
                            <div key={cat}>
                                <div className="label">{cat}</div>
                                <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 xl:grid-cols-4">
                                    {available
                                        .filter((p) => (p.category || 'Autres') === cat)
                                        .map((p) => (
                                            <button key={p.id} onClick={() => add(p)} disabled={p.track_stock && p.stock <= 0} className="card relative p-3 text-left transition hover:border-volt-text/60 disabled:opacity-40">
                                                <div className="text-sm font-semibold">{p.name}</div>
                                                <div className="mt-1 flex items-baseline justify-between">
                                                    <span className="h-display text-xl text-volt-text">{euros(p.price_cents)}</span>
                                                    {p.track_stock && <span className={`text-xs ${low(p) ? 'text-warn' : 'text-faint'}`}>stock {p.stock}</span>}
                                                </div>
                                                {cart[p.id] ? <span className="absolute -top-2 -right-2 flex size-6 items-center justify-center rounded-full bg-volt text-xs font-bold text-volt-ink">{cart[p.id]}</span> : null}
                                            </button>
                                        ))}
                                </div>
                            </div>
                        ))}
                    </div>
                    <Card title="Panier" className="h-fit lg:sticky lg:top-5">
                        {lines.length === 0 ? (
                            <p className="text-sm text-muted">Touche un produit pour l'ajouter.</p>
                        ) : (
                            <ul className="mb-4 space-y-2">
                                {lines.map((l) => (
                                    <li key={l.product.id} className="flex items-center justify-between gap-2 text-sm">
                                        <span className="min-w-0 flex-1 truncate">{l.product.name}</span>
                                        <span className="flex items-center gap-1">
                                            <button className="btn btn-sm px-2" onClick={() => add(l.product, -1)}>
                                                −
                                            </button>
                                            <span className="w-5 text-center">{l.qty}</span>
                                            <button className="btn btn-sm px-2" disabled={l.qty >= limit(l.product)} onClick={() => add(l.product, 1)}>
                                                +
                                            </button>
                                        </span>
                                        <span className="w-16 text-right font-semibold">{euros(l.qty * l.product.price_cents)}</span>
                                    </li>
                                ))}
                            </ul>
                        )}
                        <div className="flex items-baseline justify-between border-t border-line pt-3">
                            <span className="label mb-0">Total</span>
                            <span className="h-display text-3xl">{euros(total)}</span>
                        </div>
                        <button className="btn btn-primary mt-3 w-full py-3" disabled={!lines.length} onClick={() => setCheckout(true)}>
                            Encaisser
                        </button>
                    </Card>
                </div>
            )}

            {tab === 'stock' && (
                <div className="card overflow-x-auto">
                    <table className="tbl">
                        <thead>
                            <tr>
                                <th>Produit</th>
                                <th>Catégorie</th>
                                <th className="text-right">Prix</th>
                                <th className="text-right">Achat</th>
                                <th className="text-right">Stock</th>
                                <th />
                            </tr>
                        </thead>
                        <tbody>
                            {products.map((p) => (
                                <tr key={p.id} className={p.active ? '' : 'opacity-50'}>
                                    <td>
                                        <div className="font-semibold">{p.name}</div>
                                        <div className="text-xs text-faint">{p.sku}</div>
                                    </td>
                                    <td className="text-muted">{p.category}</td>
                                    <td className="text-right">{euros(p.price_cents)}</td>
                                    <td className="text-right text-muted">{euros(p.cost_cents)}</td>
                                    <td className="text-right">
                                        {p.track_stock ? <Badge tone={p.stock <= 0 ? 'danger' : low(p) ? 'warn' : 'ok'}>{p.stock}</Badge> : <span className="text-xs text-faint">non suivi</span>}
                                    </td>
                                    <td className="text-right whitespace-nowrap">
                                        {isAdmin && (
                                            <>
                                                {p.track_stock && (
                                                    <>
                                                        <button className="btn btn-sm" onClick={() => setMoving(p)}>
                                                            Stock
                                                        </button>{' '}
                                                    </>
                                                )}
                                                <button className="btn btn-sm" onClick={() => setEditing(p)} title="Modifier">
                                                    <Icon name="edit" className="size-3.5" />
                                                </button>{' '}
                                                <button
                                                    className="btn btn-sm"
                                                    title="Retirer de la boutique"
                                                    onClick={() =>
                                                        ask(`Retirer ${p.name} de la boutique ? Déjà vendu, il est archivé et reste dans l'historique ; jamais vendu, il est supprimé.`).then((ok) => ok && router.delete(`/produits/${p.id}`, { preserveScroll: true }))
                                                    }
                                                >
                                                    <Icon name="trash" className="size-3.5" />
                                                </button>
                                            </>
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                    {archived.length > 0 && (
                        <div className="border-t border-line px-4 py-3">
                            <div className="label">Produits archivés</div>
                            <ul className="divide-y divide-line text-sm">
                                {archived.map((p) => (
                                    <li key={p.id} className="flex items-center justify-between gap-2 py-2">
                                        <span className="text-muted">
                                            {p.name} · {euros(p.price_cents)}
                                        </span>
                                        {isAdmin && (
                                            <button className="btn btn-sm" onClick={() => router.post(`/produits/${p.id}/restauration`, {}, { preserveScroll: true })}>
                                                Remettre en vente
                                            </button>
                                        )}
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}
                </div>
            )}

            {tab === 'sales' && (
                <div className="card">
                    {sales.length === 0 && <Empty>Aucune vente.</Empty>}
                    <ul className="divide-y divide-line">
                        {sales.map((s) => (
                            <li key={s.id} className={`flex flex-wrap items-center justify-between gap-2 px-4 py-3 text-sm ${s.status === 'cancelled' ? 'opacity-50' : ''}`}>
                                <span className="min-w-0">
                                    <span className="block font-semibold">{(s.items ?? []).map((i) => `${i.quantity}× ${i.name}`).join(', ')}</span>
                                    <span className="text-xs text-muted">
                                        n°{s.id} · {dateTime(s.created_at)} ·{' '}
                                        {s.user_id ? (
                                            <Link href={`/adherents/${s.user_id}`} className="text-ink underline-offset-2 hover:underline">
                                                {s.customer_name}
                                            </Link>
                                        ) : (
                                            <span>{s.customer_name} (de passage)</span>
                                        )}{' '}
                                        · {saleMethodLabel(s.payment_method)}
                                        {s.seller && ` · vendu par ${s.seller.first_name}`}
                                    </span>
                                </span>
                                <span className="flex items-center gap-2">
                                    <span className="font-semibold">{euros(s.total_cents)}</span>
                                    {s.status !== 'cancelled' && s.payment && <Badge tone={statusTone[s.payment.status]}>{paymentStatusLabel[s.payment.status]}</Badge>}
                                    {s.status !== 'cancelled' && (
                                        <button className="btn btn-sm" onClick={() => setAssigning(s)}>
                                            Client
                                        </button>
                                    )}
                                    {s.status === 'cancelled' ? (
                                        <Badge>Annulée</Badge>
                                    ) : (
                                        isAdmin && (
                                            <button className="btn btn-sm" onClick={() => ask('Annuler la vente et remettre les articles en stock ?').then((ok) => ok && router.post(`/ventes/${s.id}/annulation`, {}, { preserveScroll: true }))}>
                                                Annuler
                                            </button>
                                        )
                                    )}
                                </span>
                            </li>
                        ))}
                    </ul>
                </div>
            )}

            {tab === 'moves' && (
                <div className="card overflow-x-auto">
                    <table className="tbl">
                        <thead>
                            <tr>
                                <th>Date</th>
                                <th>Produit</th>
                                <th>Motif</th>
                                <th className="text-right">Quantité</th>
                                <th>Par</th>
                            </tr>
                        </thead>
                        <tbody>
                            {movements.map((m) => (
                                <tr key={m.id}>
                                    <td className="whitespace-nowrap text-muted">{dateTime(m.created_at)}</td>
                                    <td>{m.product?.name}</td>
                                    <td className="text-muted">
                                        {reasons[m.reason] ?? m.reason}
                                        {m.note && ` · ${m.note}`}
                                    </td>
                                    <td className={`text-right font-semibold ${m.delta > 0 ? 'text-ok' : 'text-danger'}`}>{m.delta > 0 ? `+${m.delta}` : m.delta}</td>
                                    <td className="text-muted">{m.author ? fullName(m.author) : '—'}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}

            <Modal open={checkout} onClose={() => setCheckout(false)} title={`Encaisser ${euros(total)}`}>
                {checkout && (
                    <CheckoutForm
                        lines={lines.map((l) => ({ product_id: l.product.id, quantity: l.qty }))}
                        onDone={() => {
                            setCheckout(false);
                            setCart({});
                        }}
                    />
                )}
            </Modal>
            <Modal open={editing !== null} onClose={() => setEditing(null)} title={editing === 'new' ? 'Nouveau produit' : 'Modifier le produit'}>
                {editing !== null && <ProductForm product={editing === 'new' ? undefined : editing} onDone={() => setEditing(null)} />}
            </Modal>
            <Modal open={assigning !== null} onClose={() => setAssigning(null)} title={`Client de la vente n°${assigning?.id ?? ''}`}>
                {assigning && <SaleCustomerForm sale={assigning} onDone={() => setAssigning(null)} />}
            </Modal>
            <Modal open={moving !== null} onClose={() => setMoving(null)} title={`Stock : ${moving?.name ?? ''}`}>
                {moving && <StockForm product={moving} onDone={() => setMoving(null)} />}
            </Modal>
        </AppLayout>
    );
}

function CheckoutForm({ lines, onDone }: { lines: { product_id: number; quantity: number }[]; onDone: () => void }) {
    const [member, setMember] = useState<MemberOption | null>(null);
    const form = useForm({ lines, customer_name: '', payment_method: 'card', note: '' });
    const named = member !== null || form.data.customer_name.trim() !== '';
    const onTab = form.data.payment_method === 'account';
    const blocked = !named ? "Choisis l'adhérent ou nomme le client" : onTab && !member ? "Choisis l'adhérent pour mettre la vente sur son compte" : undefined;
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.transform((d) => ({ ...d, user_id: member?.id ?? null, customer_name: member ? '' : d.customer_name }));
                form.post('/ventes', { preserveScroll: true, onSuccess: onDone });
            }}
            className="space-y-3"
        >
            <CustomerPicker member={member} setMember={setMember} name={form.data.customer_name} setName={(v) => form.setData('customer_name', v)} />
            <div>
                <span className="label">Paiement</span>
                <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
                    {[
                        ['card', 'CB'],
                        ['cash', 'Espèces'],
                        ['transfer', 'Virement'],
                        ['account', 'Sur le compte'],
                    ].map(([value, label]) => (
                        <button type="button" key={value} onClick={() => form.setData('payment_method', value)} className={`btn ${form.data.payment_method === value ? 'btn-primary' : ''}`}>
                            {label}
                        </button>
                    ))}
                </div>
                {form.errors.payment_method && <span className="text-xs text-danger">{form.errors.payment_method}</span>}
            </div>
            {Object.entries(form.errors)
                .filter(([k]) => k.startsWith('lines'))
                .map(([k, v]) => (
                    <p key={k} className="text-xs text-danger">
                        {v}
                    </p>
                ))}
            <div className="flex justify-end">
                <button className="btn btn-primary" disabled={form.processing || blocked !== undefined} title={blocked}>
                    Valider la vente
                </button>
            </div>
        </form>
    );
}

function ProductForm({ product, onDone }: { product?: Product; onDone: () => void }) {
    const form = useForm({
        name: product?.name ?? '',
        category: product?.category ?? '',
        sku: product?.sku ?? '',
        price_cents: product?.price_cents ?? 0,
        cost_cents: product?.cost_cents ?? 0,
        stock: product ? product.stock : 0,
        low_stock_threshold: product?.low_stock_threshold ?? 3,
        active: product?.active ?? true,
        track_stock: product?.track_stock ?? true,
    });
    const money = (key: 'price_cents' | 'cost_cents', label: string) => (
        <Field label={label} error={form.errors[key]}>
            <input type="number" step="0.01" min={0} max={10000} className="field" value={form.data[key] / 100} onChange={(e) => form.setData(key, Math.round(Number(e.target.value) * 100))} />
        </Field>
    );
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                if (product) form.put(`/produits/${product.id}`, { preserveScroll: true, onSuccess: onDone });
                else form.post('/produits', { preserveScroll: true, onSuccess: onDone });
            }}
            className="grid grid-cols-2 gap-3"
        >
            <Field label="Nom" error={form.errors.name} className="col-span-2">
                <input className="field" value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} required />
            </Field>
            <Field label="Catégorie" error={form.errors.category}>
                <input className="field" list="categories" value={form.data.category} onChange={(e) => form.setData('category', e.target.value)} />
                <datalist id="categories">
                    {['Textile', 'Nutrition', 'Accessoires', 'Équipement'].map((c) => (
                        <option key={c} value={c} />
                    ))}
                </datalist>
            </Field>
            <Field label="Référence" error={form.errors.sku}>
                <input className="field" value={form.data.sku} onChange={(e) => form.setData('sku', e.target.value)} />
            </Field>
            {money('price_cents', 'Prix de vente (€)')}
            {money('cost_cents', "Prix d'achat (€)")}
            <label className="col-span-2 flex items-center gap-2 text-sm">
                <input type="checkbox" checked={form.data.track_stock} onChange={(e) => form.setData('track_stock', e.target.checked)} className="accent-volt-text" /> Suivre le stock
                <span className="text-xs text-faint">(décoché : vendu sans compter, ex. café, location)</span>
            </label>
            {!product && form.data.track_stock && (
                <Field label="Stock initial" error={form.errors.stock}>
                    <input type="number" min={0} className="field" value={form.data.stock} onChange={(e) => form.setData('stock', Number(e.target.value))} />
                </Field>
            )}
            {form.data.track_stock && (
                <Field label="Alerte stock bas à" error={form.errors.low_stock_threshold}>
                    <input type="number" min={0} className="field" value={form.data.low_stock_threshold} onChange={(e) => form.setData('low_stock_threshold', Number(e.target.value))} />
                </Field>
            )}
            <label className="col-span-2 flex items-center gap-2 text-sm">
                <input type="checkbox" checked={form.data.active} onChange={(e) => form.setData('active', e.target.checked)} className="accent-volt-text" /> En vente
            </label>
            <div className="col-span-2 flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    Enregistrer
                </button>
            </div>
        </form>
    );
}

function StockForm({ product, onDone }: { product: Product; onDone: () => void }) {
    const [direction, setDirection] = useState<'in' | 'out' | 'set'>('in');
    const [qty, setQty] = useState(1);
    const form = useForm({ delta: 0, reason: 'purchase', note: '' });
    const delta = direction === 'in' ? qty : direction === 'out' ? -qty : qty - product.stock;
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.transform((d) => ({ ...d, delta, reason: direction === 'in' ? 'purchase' : direction === 'out' ? d.reason : 'adjust' }));
                form.post(`/produits/${product.id}/stock`, { preserveScroll: true, onSuccess: onDone });
            }}
            className="space-y-3"
        >
            <p className="text-sm text-muted">Stock actuel : {product.stock}</p>
            <div className="grid grid-cols-3 gap-2">
                {(
                    [
                        ['in', 'Réception'],
                        ['out', 'Sortie'],
                        ['set', 'Inventaire'],
                    ] as const
                ).map(([value, label]) => (
                    <button type="button" key={value} onClick={() => setDirection(value)} className={`btn ${direction === value ? 'btn-primary' : ''}`}>
                        {label}
                    </button>
                ))}
            </div>
            <Field label={direction === 'set' ? 'Quantité comptée' : 'Quantité'} error={form.errors.delta}>
                <input type="number" min={0} className="field" value={qty} onChange={(e) => setQty(Number(e.target.value))} />
            </Field>
            {direction === 'out' && (
                <Field label="Motif">
                    <select className="field" value={form.data.reason} onChange={(e) => form.setData('reason', e.target.value)}>
                        <option value="loss">Perte / casse</option>
                        <option value="return">Retour fournisseur</option>
                        <option value="adjust">Correction</option>
                    </select>
                </Field>
            )}
            <Field label="Note">
                <input className="field" value={form.data.note} onChange={(e) => form.setData('note', e.target.value)} placeholder="ex. bon de livraison n°…" />
            </Field>
            <div className="flex items-center justify-between">
                <span className="text-sm text-muted">
                    Nouveau stock : <strong className="text-ink">{product.stock + delta}</strong>
                </span>
                <button className="btn btn-primary" disabled={form.processing || delta === 0}>
                    Valider
                </button>
            </div>
        </form>
    );
}

function CustomerPicker({ member, setMember, name, setName }: { member: MemberOption | null; setMember: (m: MemberOption | null) => void; name: string; setName: (v: string) => void }) {
    return (
        <div>
            <span className="label">Client</span>
            {member ? (
                <div className="flex items-center justify-between rounded-lg bg-surface-2 px-3 py-2 text-sm">
                    {member.first_name} {member.last_name}
                    <button type="button" className="text-muted" onClick={() => setMember(null)}>
                        <Icon name="x" className="size-4" />
                    </button>
                </div>
            ) : (
                <>
                    <MemberPicker onPick={setMember} />
                    <input className="field mt-2" placeholder="…ou nom du client de passage" value={name} onChange={(e) => setName(e.target.value)} />
                </>
            )}
        </div>
    );
}

function SaleCustomerForm({ sale, onDone }: { sale: Sale; onDone: () => void }) {
    const [member, setMember] = useState<MemberOption | null>(sale.user ? { ...sale.user, offer_name: null, sub_status: null } : null);
    const form = useForm({ customer_name: sale.user_id ? '' : sale.customer_name });
    const owed = sale.payment?.status === 'pending';
    const named = member !== null || (!owed && form.data.customer_name.trim() !== '');
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                form.transform((d) => ({ user_id: member?.id ?? null, customer_name: member ? '' : d.customer_name }));
                form.put(`/ventes/${sale.id}/client`, { preserveScroll: true, onSuccess: onDone });
            }}
            className="space-y-3"
        >
            <CustomerPicker member={member} setMember={setMember} name={form.data.customer_name} setName={(v) => form.setData('customer_name', v)} />
            <p className="text-xs text-faint">
                {owed ? 'Vente à régler sur le compte : elle passe sur la fiche de l’adhérent choisi.' : "Le paiement de la vente suit : il apparaît sur la fiche de l'adhérent choisi."}
            </p>
            <div className="flex justify-end">
                <button className="btn btn-primary" disabled={form.processing || !named}>
                    Enregistrer
                </button>
            </div>
        </form>
    );
}
