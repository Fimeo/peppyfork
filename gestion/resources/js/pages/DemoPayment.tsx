import { Form, Head } from '@inertiajs/react';

import { euros } from '@/lib/format';
import type { Subscription } from '@/lib/types';

interface Props {
    subscription?: Subscription;
    box?: { name: string; logo_url: string };
    fee?: number;
    done?: boolean;
    action?: string;
}

export default function DemoPayment({ subscription, box, fee = 0, done, action }: Props) {
    return (
        <div className="flex min-h-dvh items-center justify-center bg-[#f6f7f9] px-4 py-10 text-[#1a1a1a]">
            <Head title="Paiement" />
            <div className="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl">
                {done ? (
                    <div className="text-center">
                        <div className="mx-auto mb-3 flex size-14 items-center justify-center rounded-full bg-green-100 text-3xl text-green-600">✓</div>
                        <h1 className="text-xl font-semibold">Paiement confirmé</h1>
                        <p className="mt-2 text-sm text-gray-500">Merci ! Ton abonnement est actif. Tu peux fermer cette page.</p>
                    </div>
                ) : (
                    subscription && (
                        <>
                            <div className="mb-1 text-xs font-semibold tracking-wide text-indigo-600 uppercase">Mode démo · aucun débit réel</div>
                            <h1 className="text-lg font-semibold">{box?.name}</h1>
                            <p className="text-sm text-gray-500">
                                {subscription.user?.first_name} {subscription.user?.last_name}
                            </p>
                            <div className="my-5 space-y-2 rounded-xl bg-gray-50 p-4 text-sm">
                                <div className="flex justify-between">
                                    <span>{subscription.offer?.name}</span>
                                    <span>
                                        {euros(subscription.price_cents)}
                                        {subscription.offer?.kind === 'membership' && ' /mois'}
                                    </span>
                                </div>
                                {fee > 0 && (
                                    <div className="flex justify-between text-gray-500">
                                        <span>Frais d'inscription</span>
                                        <span>{euros(fee)}</span>
                                    </div>
                                )}
                                <div className="flex justify-between border-t pt-2 font-semibold">
                                    <span>À payer aujourd'hui</span>
                                    <span>{euros(subscription.price_cents + fee)}</span>
                                </div>
                            </div>
                            {subscription.status === 'active' ? (
                                <p className="text-center text-sm text-green-600">Cet abonnement est déjà réglé.</p>
                            ) : (
                                <Form action={action} method="post">
                                    {({ processing }) => (
                                        <>
                                            <input disabled value="4242 4242 4242 4242" className="mb-3 w-full rounded-lg border px-3 py-2 text-sm text-gray-500" />
                                            <button disabled={processing} className="w-full rounded-lg bg-indigo-600 py-3 font-semibold text-white hover:bg-indigo-700">
                                                Payer {euros(subscription.price_cents + fee)}
                                            </button>
                                        </>
                                    )}
                                </Form>
                            )}
                            <p className="mt-4 text-center text-xs text-gray-400">Mode démo : configure un prestataire de paiement (PAYMENT_PROVIDER) pour encaisser réellement.</p>
                        </>
                    )
                )}
            </div>
        </div>
    );
}
