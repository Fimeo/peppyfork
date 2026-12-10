import { Form, Head, usePage } from '@inertiajs/react';
import { useMemo, useState } from 'react';

import { euros, longDay, time } from '@/lib/format';
import { Field, useBoxTheme } from '@/lib/ui';

interface TrialClass {
    id: number;
    name: string;
    color: string;
    starts_at: string;
    ends_at: string;
    spots_left: number;
}

interface Props {
    box: {
        name: string;
        logo_url: string;
        description: string;
        address: string;
        phone: string;
        email: string;
        instagram: string;
        trial_price_cents: number;
    };
    classes: TrialClass[];
    levels: Record<string, string>;
}

const levelOrder = ['beginner', 'active', 'crossfit'];

export default function TrialForm({ box, classes, levels }: Props) {
    useBoxTheme();
    const flash = usePage().flash as { trial_request?: string } | undefined;
    const sentTo = typeof flash?.trial_request === 'string' ? flash.trial_request : null;
    const [classId, setClassId] = useState<number | null>(null);

    const days = useMemo(() => {
        const groups: { day: string; classes: TrialClass[] }[] = [];
        for (const c of classes) {
            const day = longDay(c.starts_at);
            const last = groups[groups.length - 1];
            if (last?.day === day) last.classes.push(c);
            else groups.push({ day, classes: [c] });
        }
        return groups;
    }, [classes]);

    return (
        <div className="flex min-h-dvh justify-center px-5 py-10">
            <Head title={`Séance d'essai · ${box.name}`} />
            <div className="w-full max-w-xl">
                <div className="mb-8 text-center">
                    {box.logo_url ? (
                        <img src={box.logo_url} alt="" className="mx-auto mb-4 size-16 rounded-2xl object-cover" />
                    ) : (
                        <div className="h-display mx-auto mb-4 flex size-14 items-center justify-center rounded-2xl bg-volt text-3xl text-volt-ink">
                            {box.name.slice(0, 1)}
                        </div>
                    )}
                    <h1 className="h-display text-4xl">{box.name}</h1>
                    <p className="mt-1 text-lg">Viens essayer une séance</p>
                    <p className="mt-1 text-sm text-muted">
                        {box.trial_price_cents > 0
                            ? `Séance d'essai à ${euros(box.trial_price_cents)}, à régler sur place.`
                            : 'Ta première séance est offerte.'}
                    </p>
                    {box.description && <p className="mx-auto mt-3 max-w-md text-sm text-muted">{box.description}</p>}
                </div>

                {sentTo ? (
                    <div className="card p-6 text-center">
                        <div className="mx-auto mb-3 flex size-14 items-center justify-center rounded-full bg-volt text-3xl text-volt-ink">
                            ✓
                        </div>
                        <h2 className="h-display text-2xl">Merci {sentTo} !</h2>
                        <p className="mt-2 text-sm text-muted">
                            Ta demande est bien partie. Tu vas recevoir un e-mail de confirmation, et l'équipe te
                            recontacte très vite.
                        </p>
                    </div>
                ) : (
                    <Form action="/essai" method="post" className="card space-y-4 p-5" resetOnSuccess>
                        {({ errors, processing }) => (
                            <>
                                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                                    <Field label="Prénom" error={errors.first_name}>
                                        <input
                                            name="first_name"
                                            autoComplete="given-name"
                                            required
                                            maxLength={80}
                                            className="field"
                                        />
                                    </Field>
                                    <Field label="Nom" error={errors.last_name}>
                                        <input
                                            name="last_name"
                                            autoComplete="family-name"
                                            required
                                            maxLength={80}
                                            className="field"
                                        />
                                    </Field>
                                    <Field label="E-mail" error={errors.email}>
                                        <input
                                            name="email"
                                            type="email"
                                            autoComplete="email"
                                            required
                                            className="field"
                                        />
                                    </Field>
                                    <Field label="Téléphone" error={errors.phone}>
                                        <input name="phone" type="tel" autoComplete="tel" required className="field" />
                                    </Field>
                                </div>

                                <Field label="Ton niveau" error={errors.level}>
                                    <select name="level" required className="field" defaultValue="">
                                        <option value="" disabled>
                                            Choisis…
                                        </option>
                                        {levelOrder.map((key) => (
                                            <option key={key} value={key}>
                                                {levels[key]}
                                            </option>
                                        ))}
                                    </select>
                                </Field>
                                <Field label="Ton objectif (facultatif)" error={errors.goal}>
                                    <textarea
                                        name="goal"
                                        rows={2}
                                        maxLength={1000}
                                        className="field"
                                        placeholder="Perdre du poids, préparer un Hyrox, reprendre le sport…"
                                    />
                                </Field>

                                <div>
                                    <span className="label">Ton créneau d'essai</span>
                                    <input type="hidden" name="class_id" value={classId ?? ''} />
                                    <label className="mb-2 flex items-center gap-2 rounded-xl bg-surface-2 px-3 py-2 text-sm">
                                        <input
                                            type="radio"
                                            checked={classId === null}
                                            onChange={() => setClassId(null)}
                                            className="accent-volt-text"
                                        />
                                        Je préfère être rappelé(e) pour choisir
                                    </label>
                                    {days.length === 0 ? (
                                        <p className="text-sm text-muted">
                                            Pas de créneau libre pour l'instant : on te rappelle pour en trouver un.
                                        </p>
                                    ) : (
                                        <div className="max-h-80 space-y-3 overflow-y-auto pr-1">
                                            {days.map((d) => (
                                                <div key={d.day}>
                                                    <div className="mb-1 text-xs font-semibold tracking-wide text-muted uppercase">
                                                        {d.day}
                                                    </div>
                                                    <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
                                                        {d.classes.map((c) => (
                                                            <button
                                                                type="button"
                                                                key={c.id}
                                                                onClick={() => setClassId(c.id)}
                                                                className={`rounded-xl border px-3 py-2 text-left text-sm transition ${classId === c.id ? 'border-volt-text bg-volt/15' : 'border-line bg-surface-2 hover:border-muted'}`}
                                                            >
                                                                <span className="block font-semibold">
                                                                    {time(c.starts_at)}
                                                                </span>
                                                                <span className="flex items-center gap-1.5 truncate text-xs text-muted">
                                                                    <span
                                                                        className="size-2 shrink-0 rounded-full"
                                                                        style={{ background: c.color }}
                                                                    />
                                                                    {c.name}
                                                                </span>
                                                                {c.spots_left <= 3 && (
                                                                    <span className="text-[11px] text-warn">
                                                                        {c.spots_left} place(s)
                                                                    </span>
                                                                )}
                                                            </button>
                                                        ))}
                                                    </div>
                                                </div>
                                            ))}
                                        </div>
                                    )}
                                    {errors.class_id && (
                                        <span className="mt-1 block text-xs text-danger">{errors.class_id}</span>
                                    )}
                                </div>

                                {/* Left empty by people, filled in by robots */}
                                <div aria-hidden className="absolute -left-[9999px] h-0 overflow-hidden">
                                    <label>
                                        Site web
                                        <input name="website" tabIndex={-1} autoComplete="off" />
                                    </label>
                                </div>

                                <label className="flex items-start gap-2 text-sm text-muted">
                                    <input
                                        type="checkbox"
                                        name="consent"
                                        value="1"
                                        required
                                        className="mt-1 accent-volt-text"
                                    />
                                    <span>
                                        J'accepte que {box.name} conserve ces informations pour me recontacter au sujet
                                        de ma séance d'essai. Elles ne sont jamais transmises à des tiers.
                                    </span>
                                </label>
                                {errors.consent && <span className="block text-xs text-danger">{errors.consent}</span>}

                                <button className="btn btn-primary w-full py-3" disabled={processing}>
                                    Envoyer ma demande
                                </button>
                            </>
                        )}
                    </Form>
                )}

                <div className="mt-6 space-y-1 text-center text-xs text-faint">
                    {box.address && <p>{box.address}</p>}
                    <p>{[box.phone, box.email, box.instagram].filter(Boolean).join(' · ')}</p>
                </div>
            </div>
        </div>
    );
}
