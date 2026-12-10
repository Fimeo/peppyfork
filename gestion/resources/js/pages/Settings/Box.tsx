import { Link, useForm, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import AppLayout from '@/layouts/AppLayout';
import { useFeatures } from '@/lib/features';
import type { BoxSettings, BoxTheme } from '@/lib/types';
import { applyTheme, Card, Field, Icon, luminance, PageHeader, settingsTabs, Tabs, themeOf, Toggle } from '@/lib/ui';

const notificationLabels: [string, string][] = [
    ['welcome', 'Bienvenue à la création de compte'],
    ['booking_confirmation', 'Confirmation de réservation'],
    ['booking_cancelled', 'Annulation de réservation'],
    ['waitlist_promoted', "Place libérée (liste d'attente)"],
    ['class_cancelled', 'Cours annulé par la box'],
    ['class_moved', 'Cours déplacé par la box'],
    ['subscription_expiry', "Fin d'abonnement proche"],
    ['payment_failed', 'Paiement refusé'],
    ['new_feed_post', 'Nouvelle publication du feed (si demandé)'],
    ['low_stock_alert', "Stock bas (à l'équipe)"],
    ['media_tagged', 'Identification sur une photo'],
];

export default function BoxSettingsPage({ box, logoUrl, trialUrl }: { box: BoxSettings; logoUrl: string; trialUrl: string }) {
    const has = useFeatures();
    const form = useForm({
        name: box.name,
        description: box.description,
        address: box.address,
        zip: box.zip,
        city: box.city,
        phone: box.phone,
        email: box.email,
        website: box.website,
        instagram: box.instagram,
        timezone: box.timezone || 'Europe/Paris',
        booking_window_days: box.booking_window_days,
        cancellation_hours: box.cancellation_hours,
        booking_closes_minutes: box.booking_closes_minutes,
        wod_reveal: box.wod_reveal || 'day_before',
        planning_publication: box.planning_publication || 'rolling',
        planning_visible_days: box.planning_visible_days ?? 28,
        planning_publish_weekday: box.planning_publish_weekday || 7,
        planning_publish_time: box.planning_publish_time || '18:00',
        billing_anchor: box.billing_anchor || 'anniversary',
        waitlist_enabled: box.waitlist_enabled,
        late_cancel_uses_session: box.late_cancel_uses_session,
        no_show_uses_session: box.no_show_uses_session,
        checkin_required: box.checkin_required,
        no_show_fee_cents: box.no_show_fee_cents ?? 0,
        no_show_ban_after: box.no_show_ban_after ?? 0,
        no_show_ban_window_days: box.no_show_ban_window_days || 30,
        no_show_ban_days: box.no_show_ban_days || 7,
        dropin_price_cents: box.dropin_price_cents,
        trial_price_cents: box.trial_price_cents,
        notifications: box.notifications ?? {},
        checkin_enabled: box.checkin_enabled,
        checkin_qr: box.checkin_qr,
        checkin_geo: box.checkin_geo,
        latitude: box.latitude as number | null,
        longitude: box.longitude as number | null,
        checkin_radius_m: box.checkin_radius_m || 150,
        checkin_opens_minutes: box.checkin_opens_minutes,
        checkin_closes_minutes: box.checkin_closes_minutes,
        primary_color: box.primary_color || '#d8ff3e',
        secondary_color: box.secondary_color || '#9db4ff',
        logo: null as File | null,
        remove_logo: false,
    });
    // The page previews the colours being picked, and puts the saved ones back on the way out...
    const saved = usePage<{ theme?: BoxTheme }>().props.theme;
    useEffect(() => {
        applyTheme(themeOf(form.data.primary_color, form.data.secondary_color));
    }, [form.data.primary_color, form.data.secondary_color]);
    useEffect(() => () => applyTheme(saved), [saved]);
    const text = (
        key: 'name' | 'address' | 'zip' | 'city' | 'phone' | 'email' | 'website' | 'instagram',
        label: string,
        className = '',
    ) => (
        <Field label={label} error={form.errors[key]} className={className}>
            <input className="field" value={form.data[key]} onChange={(e) => form.setData(key, e.target.value)} />
        </Field>
    );
    const num = (
        key:
            | 'booking_window_days'
            | 'cancellation_hours'
            | 'booking_closes_minutes'
            | 'no_show_ban_after'
            | 'no_show_ban_window_days'
            | 'no_show_ban_days',
        label: string,
        hint?: string,
    ) => (
        <Field label={label} error={form.errors[key]} hint={hint}>
            <input
                type="number"
                min={0}
                className="field"
                value={form.data[key]}
                onChange={(e) => form.setData(key, Number(e.target.value))}
            />
        </Field>
    );
    const [locating, setLocating] = useState('');
    const useMyPosition = () => {
        if (!window.isSecureContext || !navigator.geolocation) {
            setLocating("La localisation n'est pas disponible ici (elle demande une connexion HTTPS).");
            return;
        }
        setLocating('Localisation en cours…');
        navigator.geolocation.getCurrentPosition(
            (p) => {
                form.setData((d) => ({
                    ...d,
                    latitude: Number(p.coords.latitude.toFixed(6)),
                    longitude: Number(p.coords.longitude.toFixed(6)),
                }));
                setLocating(`Position relevée (précision ± ${Math.round(p.coords.accuracy)} m).`);
            },
            () => setLocating("Impossible d'obtenir ta position : autorise la localisation pour ce site."),
            { enableHighAccuracy: true, timeout: 15000 },
        );
    };
    const coordinate = (key: 'latitude' | 'longitude', label: string) => (
        <Field label={label} error={form.errors[key]}>
            <input
                type="number"
                step="any"
                className="field"
                value={form.data[key] ?? ''}
                onChange={(e) => form.setData(key, e.target.value === '' ? null : Number(e.target.value))}
            />
        </Field>
    );
    const minutes = (
        key: 'checkin_opens_minutes' | 'checkin_closes_minutes' | 'checkin_radius_m',
        label: string,
        hint?: string,
    ) => (
        <Field label={label} error={form.errors[key]} hint={hint}>
            <input
                type="number"
                min={0}
                className="field"
                value={form.data[key]}
                onChange={(e) => form.setData(key, Number(e.target.value))}
            />
        </Field>
    );
    const preview = form.data.logo ? URL.createObjectURL(form.data.logo) : form.data.remove_logo ? '' : logoUrl;
    return (
        <AppLayout title="Paramètres">
            <form
                onSubmit={(e) => {
                    e.preventDefault();
                    form.post('/parametres', {
                        preserveScroll: true,
                        forceFormData: true,
                        onSuccess: () => form.setData('logo', null),
                    });
                }}
            >
                <PageHeader
                    title="Paramètres de la box"
                    actions={
                        <button className="btn btn-primary" disabled={form.processing}>
                            Enregistrer
                        </button>
                    }
                />
                <Tabs tabs={settingsTabs} current="box" />
                <div className="grid gap-5 lg:grid-cols-3">
                    <div className="space-y-5 lg:col-span-2">
                        <Card title="Identité">
                            <div className="mb-4 flex items-center gap-4">
                                {preview ? (
                                    <img src={preview} alt="Logo" className="size-20 rounded-2xl object-cover" />
                                ) : (
                                    <span className="h-display flex size-20 items-center justify-center rounded-2xl bg-volt text-4xl text-volt-ink">
                                        {form.data.name.slice(0, 1)}
                                    </span>
                                )}
                                <div className="space-y-2">
                                    <label className="btn btn-sm cursor-pointer">
                                        Changer le logo
                                        <input
                                            type="file"
                                            accept="image/png,image/jpeg,image/webp"
                                            className="hidden"
                                            onChange={(e) =>
                                                form.setData((d) => ({
                                                    ...d,
                                                    logo: e.target.files?.[0] ?? null,
                                                    remove_logo: false,
                                                }))
                                            }
                                        />
                                    </label>
                                    {(logoUrl || form.data.logo) && (
                                        <button
                                            type="button"
                                            className="btn btn-sm btn-danger ml-2"
                                            onClick={() =>
                                                form.setData((d) => ({ ...d, logo: null, remove_logo: true }))
                                            }
                                        >
                                            Retirer
                                        </button>
                                    )}
                                    {form.errors.logo && <p className="text-xs text-danger">{form.errors.logo}</p>}
                                    <p className="text-xs text-faint">
                                        PNG, JPG, WebP ou SVG, 2 Mo max. Carré de préférence.
                                    </p>
                                </div>
                            </div>
                            <div className="grid grid-cols-2 gap-3">
                                {text('name', 'Nom de la box', 'col-span-2')}
                                <Field
                                    label="Description"
                                    error={form.errors.description}
                                    className="col-span-2"
                                    hint="Affichée aux adhérents et dans les e-mails."
                                >
                                    <textarea
                                        className="field"
                                        rows={4}
                                        value={form.data.description}
                                        onChange={(e) => form.setData('description', e.target.value)}
                                    />
                                </Field>
                            </div>
                        </Card>
                        <Card title="Couleurs">
                            <p className="mb-3 text-sm text-muted">
                                Les couleurs de la box, dans le back-office et dans l'espace adhérent. La page en montre
                                l'aperçu avant d'enregistrer.
                            </p>
                            <div className="grid grid-cols-2 gap-3">
                                {(
                                    [
                                        [
                                            'primary_color',
                                            'Couleur principale',
                                            'Boutons, onglet actif, mises en avant',
                                        ],
                                        ['secondary_color', 'Couleur secondaire', 'Informations, badges, graphiques'],
                                    ] as const
                                ).map(([key, label, hint]) => (
                                    <Field key={key} label={label} hint={hint} error={form.errors[key]}>
                                        <div className="flex items-center gap-2">
                                            <input
                                                type="color"
                                                aria-label={label}
                                                className="h-10 w-12 shrink-0 cursor-pointer rounded-lg border border-line bg-transparent"
                                                value={form.data[key]}
                                                onChange={(e) => form.setData(key, e.target.value)}
                                            />
                                            <span className="font-mono text-sm uppercase">{form.data[key]}</span>
                                        </div>
                                    </Field>
                                ))}
                            </div>
                            <div className="mt-3 flex flex-wrap items-center gap-2">
                                <span className="btn btn-primary pointer-events-none">Bouton</span>
                                <span className="font-semibold text-volt-text">Texte mis en avant</span>
                                <span className="rounded-full bg-info/15 px-2 py-0.5 text-xs font-semibold text-info">
                                    Badge
                                </span>
                                <button
                                    type="button"
                                    className="btn btn-sm ml-auto"
                                    onClick={() =>
                                        form.setData((d) => ({
                                            ...d,
                                            primary_color: '#d8ff3e',
                                            secondary_color: '#9db4ff',
                                        }))
                                    }
                                >
                                    Couleurs par défaut
                                </button>
                            </div>
                            {luminance(form.data.primary_color) < 0.1 && (
                                <p className="mt-2 text-xs text-warn">
                                    Couleur principale très sombre : le texte mis en avant sera peu lisible sur le fond
                                    noir de l'interface. Préfère une teinte plus vive.
                                </p>
                            )}
                        </Card>
                        <Card title="Coordonnées">
                            <div className="grid grid-cols-2 gap-3">
                                {text('address', 'Adresse', 'col-span-2')}
                                {text('zip', 'Code postal')}
                                {text('city', 'Ville')}
                                {text('phone', 'Téléphone')}
                                {text('email', 'E-mail de contact')}
                                {text('website', 'Site web')}
                                {text('instagram', 'Instagram')}
                            </div>
                        </Card>
                        <Card title="Publication du planning">
                            <p className="mb-3 text-sm text-muted">
                                Jusqu'où tous les adhérents voient le planning dans leur espace. L'équipe voit toujours
                                tout. Un cours pas encore publié ne peut pas être réservé par un adhérent, mais
                                l'accueil peut toujours l'inscrire.
                            </p>
                            <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                                <Field
                                    label="Publication"
                                    error={form.errors.planning_publication}
                                    className="col-span-2 sm:col-span-1"
                                >
                                    <select
                                        className="field"
                                        value={form.data.planning_publication}
                                        onChange={(e) =>
                                            form.setData(
                                                'planning_publication',
                                                e.target.value as typeof form.data.planning_publication,
                                            )
                                        }
                                    >
                                        <option value="rolling">En continu, X jours à l'avance</option>
                                        <option value="weekly">Semaine par semaine</option>
                                    </select>
                                </Field>
                                {form.data.planning_publication === 'rolling' ? (
                                    <Field
                                        label="Visible (jours à l'avance)"
                                        error={form.errors.planning_visible_days}
                                        hint="0 : seulement le jour même"
                                    >
                                        <input
                                            type="number"
                                            min={0}
                                            max={90}
                                            className="field"
                                            value={form.data.planning_visible_days}
                                            onChange={(e) =>
                                                form.setData('planning_visible_days', Number(e.target.value))
                                            }
                                        />
                                    </Field>
                                ) : (
                                    <>
                                        <Field
                                            label="Semaine suivante publiée le"
                                            error={form.errors.planning_publish_weekday}
                                        >
                                            <select
                                                className="field"
                                                value={form.data.planning_publish_weekday}
                                                onChange={(e) =>
                                                    form.setData('planning_publish_weekday', Number(e.target.value))
                                                }
                                            >
                                                {[
                                                    'Lundi',
                                                    'Mardi',
                                                    'Mercredi',
                                                    'Jeudi',
                                                    'Vendredi',
                                                    'Samedi',
                                                    'Dimanche',
                                                ].map((d, i) => (
                                                    <option key={d} value={i + 1}>
                                                        {d}
                                                    </option>
                                                ))}
                                            </select>
                                        </Field>
                                        <Field label="À" error={form.errors.planning_publish_time}>
                                            <input
                                                type="time"
                                                className="field"
                                                value={form.data.planning_publish_time}
                                                onChange={(e) => form.setData('planning_publish_time', e.target.value)}
                                            />
                                        </Field>
                                    </>
                                )}
                            </div>
                            {form.data.planning_publication === 'weekly' && (
                                <p className="mt-2 text-xs text-faint">
                                    Les adhérents voient la semaine en cours, puis la suivante à partir du jour et de
                                    l'heure choisis.
                                </p>
                            )}
                        </Card>
                        <Card title="Abonnements mensuels">
                            <Field label="Échéance des abonnements" error={form.errors.billing_anchor}>
                                <select
                                    className="field"
                                    value={form.data.billing_anchor}
                                    onChange={(e) =>
                                        form.setData(
                                            'billing_anchor',
                                            e.target.value as typeof form.data.billing_anchor,
                                        )
                                    }
                                >
                                    <option value="anniversary">
                                        Date anniversaire (le jour où l'abonnement a commencé)
                                    </option>
                                    <option value="first_of_month">Le 1er du mois, premier mois au prorata</option>
                                </select>
                            </Field>
                            <p className="mt-2 text-xs text-faint">
                                {form.data.billing_anchor === 'first_of_month'
                                    ? "Un abonnement à 100 € commencé le 21 d'un mois de 30 jours paie 33,33 € pour les 10 premiers jours, puis 100 € chaque 1er du mois."
                                    : 'Un abonnement commencé le 21 est payé le 21 de chaque mois (le dernier jour du mois quand il est plus court).'}{' '}
                                Le choix s'applique aux nouveaux abonnements : ceux en cours gardent leur échéance.
                            </p>
                        </Card>
                        <Card title="Réservations">
                            <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                                {num('booking_window_days', 'Ouverture (jours avant)')}
                                {num(
                                    'cancellation_hours',
                                    'Annulation gratuite (h avant)',
                                    'En deçà : annulation tardive',
                                )}
                                {num('booking_closes_minutes', 'Clôture (min avant)')}
                                {has('programming') && (
                                    <Field
                                        label="Les adhérents voient le WOD"
                                        error={form.errors.wod_reveal}
                                        className="col-span-2 sm:col-span-3"
                                    >
                                        <select
                                            className="field"
                                            value={form.data.wod_reveal}
                                            onChange={(e) =>
                                                form.setData('wod_reveal', e.target.value as typeof form.data.wod_reveal)
                                            }
                                        >
                                            <option value="immediate">Dès qu'il est publié aux adhérents</option>
                                            <option value="day_before">La veille à 18 h</option>
                                            <option value="same_day">Le jour même</option>
                                        </select>
                                    </Field>
                                )}
                                <Field label="Prix drop-in (€)" error={form.errors.dropin_price_cents}>
                                    <input
                                        type="number"
                                        step="0.5"
                                        className="field"
                                        value={form.data.dropin_price_cents / 100}
                                        onChange={(e) =>
                                            form.setData('dropin_price_cents', Math.round(Number(e.target.value) * 100))
                                        }
                                    />
                                </Field>
                                <Field label="Prix séance d'essai (€)" error={form.errors.trial_price_cents}>
                                    <input
                                        type="number"
                                        step="0.5"
                                        className="field"
                                        value={form.data.trial_price_cents / 100}
                                        onChange={(e) =>
                                            form.setData('trial_price_cents', Math.round(Number(e.target.value) * 100))
                                        }
                                    />
                                </Field>
                                <Field label="Fuseau horaire" error={form.errors.timezone}>
                                    <select
                                        className="field"
                                        value={form.data.timezone}
                                        onChange={(e) => form.setData('timezone', e.target.value)}
                                    >
                                        {[
                                            'Europe/Paris',
                                            'Europe/Brussels',
                                            'Europe/Zurich',
                                            'Europe/Luxembourg',
                                            'America/Montreal',
                                            'Indian/Reunion',
                                            'America/Martinique',
                                            'Pacific/Noumea',
                                        ].map((tz) => (
                                            <option key={tz}>{tz}</option>
                                        ))}
                                    </select>
                                </Field>
                            </div>
                            <div className="mt-3 divide-y divide-line">
                                <Toggle
                                    checked={form.data.waitlist_enabled}
                                    onChange={(v) => form.setData('waitlist_enabled', v)}
                                    label="Liste d'attente quand un cours est complet"
                                />
                                <Toggle
                                    checked={form.data.late_cancel_uses_session}
                                    onChange={(v) => form.setData('late_cancel_uses_session', v)}
                                    label="Une annulation tardive de l’adhérent décompte la séance (carte et quota)"
                                />
                            </div>
                        </Card>
                        {has('no_shows') && (
                            <Card title="Absences">
                                <p className="mb-3 text-sm text-muted">
                                    Un adhérent inscrit qui ne vient pas : marqué absent par le coach sur le cours, ou pas pointé
                                    à la fin du cours si la box demande de valider sa présence à chaque fois. Il reçoit un e-mail (modèle « Absence à un cours
                                    réservé », désactivable), et l'équipe peut lever la pénalité depuis sa fiche.
                                </p>
                                <div className="divide-y divide-line">
                                    <Toggle
                                        checked={form.data.no_show_uses_session}
                                        onChange={(v) => form.setData('no_show_uses_session', v)}
                                        label="Une absence décompte la séance (carte et quota)"
                                    />
                                </div>
                                <div className="mt-3 grid grid-cols-2 gap-3 sm:grid-cols-4">
                                    <Field
                                        label="Frais d'absence (€)"
                                        error={form.errors.no_show_fee_cents}
                                        hint="0 : pas de frais"
                                    >
                                        <input
                                            type="number"
                                            step="0.5"
                                            min={0}
                                            className="field"
                                            value={form.data.no_show_fee_cents / 100}
                                            onChange={(e) =>
                                                form.setData('no_show_fee_cents', Math.round(Number(e.target.value) * 100))
                                            }
                                        />
                                    </Field>
                                    {num('no_show_ban_after', 'Suspendre après (absences)', '0 : jamais')}
                                    {num('no_show_ban_window_days', 'Sur (jours)')}
                                    {num('no_show_ban_days', 'Suspension (jours)')}
                                </div>
                            </Card>
                        )}
                        {has('checkin') && (
                            <Card title="Pointage des adhérents">
                                <p className="mb-3 text-sm text-muted">
                                    Les adhérents valident eux-mêmes leur présence depuis leur espace, en scannant le QR
                                    code affiché à l'entrée ou avec la position de leur téléphone. Ils peuvent pointer au
                                    cours suivant même si le précédent n'est pas fini.
                                </p>
                                <div className="divide-y divide-line">
                                    <Toggle
                                        checked={form.data.checkin_enabled}
                                        onChange={(v) => form.setData('checkin_enabled', v)}
                                        label="Activer le pointage en autonomie"
                                    />
                                    {form.data.checkin_enabled && (
                                        <>
                                            <Toggle
                                                checked={form.data.checkin_qr}
                                                onChange={(v) => form.setData('checkin_qr', v)}
                                                label="Par QR code (à afficher sur un écran ou une tablette à l'entrée)"
                                            />
                                            <Toggle
                                                checked={form.data.checkin_geo}
                                                onChange={(v) => form.setData('checkin_geo', v)}
                                                label="Par géolocalisation (« Je suis à la box »)"
                                            />
                                            <Toggle
                                                checked={form.data.checkin_required}
                                                onChange={(v) => form.setData('checkin_required', v)}
                                                label="Les adhérents valident leur présence à chaque cours : sans pointage, ils sont marqués absents à la fin du cours"
                                            />
                                        </>
                                    )}
                                </div>
                                {form.errors.checkin_qr && (
                                    <p className="mt-1 text-xs text-danger">{form.errors.checkin_qr}</p>
                                )}
                                {form.data.checkin_enabled && (
                                    <div className="mt-3 grid grid-cols-2 gap-3 sm:grid-cols-3">
                                        {minutes(
                                            'checkin_opens_minutes',
                                            'Ouverture (min avant)',
                                            'Avant le début du cours',
                                        )}
                                        {minutes(
                                            'checkin_closes_minutes',
                                            'Fermeture (min après)',
                                            'Après le début du cours',
                                        )}
                                        {form.data.checkin_geo && (
                                            <>
                                                {minutes('checkin_radius_m', 'Rayon (mètres)', 'Autour de la box')}
                                                {coordinate('latitude', 'Latitude')}
                                                {coordinate('longitude', 'Longitude')}
                                                <div className="col-span-2 flex flex-col justify-end gap-1 sm:col-span-1">
                                                    <button type="button" className="btn btn-sm" onClick={useMyPosition}>
                                                        <Icon name="pin" className="size-4" /> Utiliser ma position actuelle
                                                    </button>
                                                </div>
                                                {locating && (
                                                    <p className="col-span-2 text-xs text-muted sm:col-span-3">
                                                        {locating}
                                                    </p>
                                                )}
                                            </>
                                        )}
                                    </div>
                                )}
                                {form.data.checkin_enabled &&
                                    form.data.checkin_qr &&
                                    box.checkin_enabled &&
                                    box.checkin_qr && (
                                        <Link href="/checkin/affiche" className="btn btn-sm mt-3">
                                            <Icon name="qr" className="size-4" /> Ouvrir le QR code à afficher
                                        </Link>
                                    )}
                            </Card>
                        )}
                    </div>
                    <div className="space-y-5">
                    {has('prospects') && <TrialLink url={trialUrl} boxName={box.name} />}
                    <Card title="Notifications e-mail" className="h-fit">
                        <p className="mb-3 text-xs text-muted">Les textes se modifient dans E-mails & relances.</p>
                        <div className="divide-y divide-line">
                            {notificationLabels.map(([key, label]) => (
                                <Toggle
                                    key={key}
                                    checked={!!form.data.notifications[key]}
                                    onChange={(v) =>
                                        form.setData('notifications', { ...form.data.notifications, [key]: v })
                                    }
                                    label={label}
                                />
                            ))}
                        </div>
                    </Card>
                    </div>
                </div>
            </form>
        </AppLayout>
    );
}

// TrialLink is what the box shares to bring in newcomers: the public trial form's address, and a
// button to paste on its website. A plain link rather than an iframe, which browsers keep from
// sending the form's session from another site...
function TrialLink({ url, boxName }: { url: string; boxName: string }) {
    const [copied, setCopied] = useState('');
    const snippet = `<a href="${url}" target="_blank" rel="noopener" style="display:inline-block;padding:12px 22px;border-radius:12px;background:#111;color:#fff;font-weight:600;text-decoration:none;font-family:sans-serif">Réserver une séance d'essai chez ${boxName.replace(/[<>"&]/g, '')}</a>`;
    const copy = (key: string, text: string) => {
        void navigator.clipboard?.writeText(text);
        setCopied(key);
        setTimeout(() => setCopied(''), 2000);
    };
    return (
        <Card title="Séance d'essai en ligne" className="h-fit">
            <p className="mb-3 text-xs text-muted">
                Le formulaire public crée un prospect, réserve l'essai sur un cours ouvert aux essais (réglable par type de cours dans le planning
                type) et prévient l'équipe.
            </p>
            <Field label="Lien à partager">
                <div className="flex gap-2">
                    <input className="field" readOnly value={url} onFocus={(e) => e.target.select()} />
                    <button type="button" className="btn btn-sm" onClick={() => copy('url', url)}>
                        <Icon name={copied === 'url' ? 'check' : 'copy'} className="size-4" />
                    </button>
                </div>
            </Field>
            <Field label="Bouton pour votre site" className="mt-3" hint="À coller dans le code HTML de votre site.">
                <textarea className="field font-mono text-xs" rows={4} readOnly value={snippet} onFocus={(e) => e.target.select()} />
            </Field>
            <div className="mt-2 flex flex-wrap gap-2">
                <button type="button" className="btn btn-sm" onClick={() => copy('snippet', snippet)}>
                    <Icon name={copied === 'snippet' ? 'check' : 'copy'} className="size-4" /> Copier le bouton
                </button>
                <a href={url} target="_blank" rel="noopener" className="btn btn-sm">
                    <Icon name="eye" className="size-4" /> Voir le formulaire
                </a>
                <Link href="/prospects" className="btn btn-sm">
                    <Icon name="user" className="size-4" /> Prospects
                </Link>
            </div>
        </Card>
    );
}
