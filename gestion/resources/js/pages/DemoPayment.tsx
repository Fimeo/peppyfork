import { Form, Head } from '@inertiajs/react';

import { euros } from '@/lib/format';

interface Checkout {
    customer: string;
    lines: { label: string; amount_cents: number }[];
    total_cents: number;
    recurring: boolean;
    paid: boolean;
}

interface Props {
    checkout?: Checkout;
    box?: { name: string; logo_url: string };
    done?: boolean;
    cancelled?: boolean;
    action?: string;
}

export default function DemoPayment({ checkout, box, done, cancelled, action }: Props) {
    return (
        <div className="flex min-h-dvh items-center justify-center bg-[#f6f7f9] px-4 py-10 text-[#1a1a1a]">
            <Head title="Paiement" />
            <div className="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl">
                {done ? (
                    <div className="text-center">
                        {cancelled ? (
                            <>
                                <h1 className="text-xl font-semibold">Paiement annulé</h1>
                                <p className="mt-2 text-sm text-gray-500">Rien n'a été débité.</p>
                            </>
                        ) : (
                            <>
                                <div className="mx-auto mb-3 flex size-14 items-center justify-center rounded-full bg-green-100 text-3xl text-green-600">
                                    ✓
                                </div>
                                <h1 className="text-xl font-semibold">Paiement confirmé</h1>
                                <p className="mt-2 text-sm text-gray-500">
                                    Merci ! Ton paiement est enregistré. Tu peux fermer cette page.
                                </p>
                            </>
                        )}
                        <a href="/espace" className="mt-4 inline-block text-sm font-semibold text-indigo-600">
                            Retour à mon espace
                        </a>
                    </div>
                ) : (
                    checkout && (
                        <>
                            <div className="mb-1 text-xs font-semibold tracking-wide text-indigo-600 uppercase">
                                Mode démo · aucun débit réel
                            </div>
                            <h1 className="text-lg font-semibold">{box?.name}</h1>
                            <p className="text-sm text-gray-500">{checkout.customer}</p>
                            <div className="my-5 space-y-2 rounded-xl bg-gray-50 p-4 text-sm">
                                {checkout.lines.map((l, i) => (
                                    <div
                                        key={i}
                                        className={`flex justify-between ${i > 0 ? 'text-gray-500' : ''} ${l.amount_cents < 0 ? 'text-green-700' : ''}`}
                                    >
                                        <span>{l.label}</span>
                                        <span>
                                            {l.amount_cents < 0 ? `− ${euros(-l.amount_cents)}` : euros(l.amount_cents)}
                                            {i === 0 && checkout.recurring && ' /mois'}
                                        </span>
                                    </div>
                                ))}
                                <div className="flex justify-between border-t pt-2 font-semibold">
                                    <span>À payer aujourd'hui</span>
                                    <span>{euros(checkout.total_cents)}</span>
                                </div>
                            </div>
                            {checkout.paid ? (
                                <p className="text-center text-sm text-green-600">C'est déjà réglé.</p>
                            ) : (
                                <Form action={action} method="post">
                                    {({ processing }) => (
                                        <>
                                            <input
                                                disabled
                                                value="4242 4242 4242 4242"
                                                className="mb-3 w-full rounded-lg border px-3 py-2 text-sm text-gray-500"
                                            />
                                            <button
                                                disabled={processing}
                                                className="w-full rounded-lg bg-indigo-600 py-3 font-semibold text-white hover:bg-indigo-700"
                                            >
                                                Payer {euros(checkout.total_cents)}
                                            </button>
                                        </>
                                    )}
                                </Form>
                            )}
                            <p className="mt-4 text-center text-xs text-gray-400">
                                Mode démo : configure un prestataire de paiement (PAYMENT_PROVIDER) pour encaisser
                                réellement.
                            </p>
                        </>
                    )
                )}
            </div>
        </div>
    );
}
