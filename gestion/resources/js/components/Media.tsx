import { router } from '@inertiajs/react';
import { useEffect, useRef, useState, type ReactNode } from 'react';

import { compressImage } from '@/lib/compressImage';
import { time } from '@/lib/format';
import type { ClassType, MediaItem, MediaTag, TaggablePerson } from '@/lib/types';
import { Icon } from '@/lib/ui';
import { ask } from '@/lib/confirm';

// The day of a photo ("2026-12-08"), as "mardi 8 décembre".
export function mediaDay(d: string) {
    return new Intl.DateTimeFormat('fr-FR', { weekday: 'long', day: 'numeric', month: 'long', timeZone: 'UTC' }).format(
        new Date(d.slice(0, 10) + 'T12:00:00Z'),
    );
}

export function mediaContext(m: MediaItem) {
    const what = m.class_title || m.class_type?.name || 'Séance';
    const when = mediaDay(m.date) + (m.starts_at ? ` · ${time(m.starts_at)}` : '');
    return `${m.workout_id ? 'WOD' : what} du ${when}`;
}

// groupMedia puts a gallery's photos under one heading per day and class type...
export function groupMedia(items: MediaItem[]) {
    const groups: { key: string; label: string; items: MediaItem[] }[] = [];
    for (const m of items) {
        const key = `${m.date.slice(0, 10)}|${m.class_type_id ?? ''}`;
        let group = groups.find((g) => g.key === key);
        if (!group) {
            group = { key, label: `${m.class_type?.name ?? 'Toute la journée'} du ${mediaDay(m.date)}`, items: [] };
            groups.push(group);
        }
        group.items.push(m);
    }
    return groups;
}

// What the viewer may do from the lightbox; each URL is left out when they may not.
export interface MediaActions {
    me?: number;
    deleteUrl?: (m: MediaItem) => string;
    untagUrl?: (tag: MediaTag) => string;
    // canUntag says which tags the viewer may remove: the team any, a member their own.
    canUntag?: (tag: MediaTag) => boolean;
    tagUrl?: (m: MediaItem) => string;
    people?: TaggablePerson[];
}

// memberMediaActions are what a member may do: delete their photos, take their own name off one,
// and tag the people who came with them (people, when the page gives some).
export function memberMediaActions(me: number | undefined, people?: TaggablePerson[]): MediaActions {
    return {
        me,
        deleteUrl: (m) => `/espace/photos/${m.id}`,
        untagUrl: (tag) => `/espace/identifications/${tag.id}`,
        canUntag: (tag) => tag.user_id === me,
        tagUrl: people?.length ? (m) => `/espace/photos/${m.id}/identifications` : undefined,
        people,
    };
}

export function MediaGrid({
    media,
    actions = {},
    empty,
    staff,
}: {
    media: MediaItem[];
    actions?: MediaActions;
    empty?: ReactNode;
    staff?: boolean;
}) {
    const [open, setOpen] = useState<number | null>(null);
    if (media.length === 0) return empty ? <>{empty}</> : null;
    return (
        <>
            <ul className="grid grid-cols-3 gap-1.5 sm:grid-cols-4">
                {media.map((m, i) => (
                    <li key={m.id}>
                        <MediaThumb media={m} onClick={() => setOpen(i)} staff={staff} />
                    </li>
                ))}
            </ul>
            {open !== null && <Lightbox media={media} index={open} onIndex={setOpen} actions={actions} />}
        </>
    );
}

export function MediaThumb({ media: m, onClick, staff }: { media: MediaItem; onClick: () => void; staff?: boolean }) {
    return (
        <button
            type="button"
            onClick={onClick}
            className="group relative block aspect-square w-full overflow-hidden rounded-lg bg-surface-2"
            aria-label={m.caption || 'Voir la photo'}
        >
            <img
                src={m.thumb_url}
                alt={m.caption}
                loading="lazy"
                className="size-full object-cover transition group-hover:scale-105"
            />
            <span className="absolute inset-x-1 bottom-1 flex flex-wrap gap-1">
                {m.tags.length > 0 && (
                    <span className="inline-flex items-center gap-0.5 rounded-full bg-black/70 px-1.5 py-0.5 text-[10px] font-semibold text-white">
                        <Icon name="user" className="size-3" />
                        {m.tags.length}
                    </span>
                )}
                {staff && m.visibility === 'staff' && (
                    <span className="inline-flex items-center gap-0.5 rounded-full bg-black/70 px-1.5 py-0.5 text-[10px] font-semibold text-white">
                        <Icon name="lock" className="size-3" /> Équipe
                    </span>
                )}
            </span>
        </button>
    );
}

// Lightbox shows one photo at a time over the page: arrows, keyboard and swipe move along the list.
export function Lightbox({
    media,
    index,
    onIndex,
    actions = {},
}: {
    media: MediaItem[];
    index: number;
    onIndex: (i: number | null) => void;
    actions?: MediaActions;
}) {
    const i = Math.min(index, media.length - 1);
    const m = media[i];
    const touch = useRef<number | null>(null);
    const go = (step: number) => onIndex((i + step + media.length) % media.length);

    useEffect(() => {
        const onKey = (e: KeyboardEvent) => {
            if ((e.target as HTMLElement)?.tagName === 'INPUT') return;
            if (e.key === 'Escape') onIndex(null);
            if (e.key === 'ArrowLeft') go(-1);
            if (e.key === 'ArrowRight') go(1);
        };
        window.addEventListener('keydown', onKey);
        document.body.style.overflow = 'hidden';
        return () => {
            window.removeEventListener('keydown', onKey);
            document.body.style.overflow = '';
        };
    });
    useEffect(() => {
        if (media.length === 0) onIndex(null);
    }, [media.length]);
    if (!m) return null;

    const remove = () => {
        const url = actions.deleteUrl?.(m);
        if (url) ask('Supprimer cette photo ?').then((ok) => ok && router.delete(url, { preserveScroll: true, preserveState: true }));
    };
    const untag = (tag: MediaTag) =>
        actions.untagUrl && router.delete(actions.untagUrl(tag), { preserveScroll: true, preserveState: true });

    return (
        <div
            className="fixed inset-0 z-[70] flex flex-col bg-black/95 text-white"
            role="dialog"
            aria-label="Photo"
            onTouchStart={(e) => (touch.current = e.touches[0].clientX)}
            onTouchEnd={(e) => {
                if (touch.current === null) return;
                const dx = e.changedTouches[0].clientX - touch.current;
                touch.current = null;
                if (Math.abs(dx) > 50) go(dx < 0 ? 1 : -1);
            }}
        >
            <header className="flex items-center justify-between gap-3 px-4 py-3 text-sm">
                <span className="min-w-0 truncate text-white/70">{mediaContext(m)}</span>
                <span className="flex shrink-0 items-center gap-2">
                    <span className="text-white/50">
                        {i + 1} / {media.length}
                    </span>
                    {m.can_delete && actions.deleteUrl && (
                        <button className="btn btn-sm btn-danger" onClick={remove} aria-label="Supprimer la photo">
                            <Icon name="trash" className="size-4" />
                        </button>
                    )}
                    <button className="btn btn-sm" onClick={() => onIndex(null)} aria-label="Fermer">
                        <Icon name="x" className="size-4" />
                    </button>
                </span>
            </header>
            <div className="relative flex min-h-0 flex-1 items-center justify-center px-2">
                <img key={m.id} src={m.url} alt={m.caption} className="max-h-full max-w-full object-contain" />
                {media.length > 1 && (
                    <>
                        <button
                            className="absolute top-1/2 left-2 hidden -translate-y-1/2 rounded-full bg-white/10 p-3 hover:bg-white/20 sm:block"
                            onClick={() => go(-1)}
                            aria-label="Photo précédente"
                        >
                            <Icon name="chevronLeft" className="size-6" />
                        </button>
                        <button
                            className="absolute top-1/2 right-2 hidden -translate-y-1/2 rounded-full bg-white/10 p-3 hover:bg-white/20 sm:block"
                            onClick={() => go(1)}
                            aria-label="Photo suivante"
                        >
                            <Icon name="chevronRight" className="size-6" />
                        </button>
                    </>
                )}
            </div>
            <footer className="space-y-2 px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]">
                {m.caption && <p className="text-sm">{m.caption}</p>}
                <div className="flex flex-wrap items-center gap-1.5">
                    {m.tags.map((tag) => (
                        <span
                            key={tag.id}
                            className="inline-flex items-center gap-1 rounded-full bg-white/10 px-2.5 py-1 text-xs"
                        >
                            <Icon name="user" className="size-3" />
                            {tag.user_id === actions.me ? 'Toi' : tag.name}
                            {actions.untagUrl && actions.canUntag?.(tag) && (
                                <button
                                    onClick={() => untag(tag)}
                                    className="ml-0.5 text-white/60 hover:text-white"
                                    aria-label={
                                        tag.user_id === actions.me ? 'Me retirer de la photo' : `Retirer ${tag.name}`
                                    }
                                    title={tag.user_id === actions.me ? 'Me retirer de la photo' : 'Retirer'}
                                >
                                    <Icon name="x" className="size-3" />
                                </button>
                            )}
                        </span>
                    ))}
                    {m.class_id && actions.tagUrl && actions.people && (
                        <TagPicker media={m} people={actions.people} url={actions.tagUrl(m)} />
                    )}
                </div>
                {m.uploaded_by && <p className="text-xs text-white/50">Ajoutée par {m.uploaded_by.first_name}</p>}
            </footer>
        </div>
    );
}

// TagPicker suggests who to tag: the people booked in the class first, then the others by name.
export function TagPicker({
    media,
    people,
    url,
    dark = true,
}: {
    media: MediaItem;
    people: TaggablePerson[];
    url: string;
    dark?: boolean;
}) {
    const [open, setOpen] = useState(false);
    const [q, setQ] = useState('');
    const tagged = new Set(media.tags.map((t) => t.user_id));
    const needle = q.trim().toLowerCase();
    const matches = people
        .filter((p) => !tagged.has(p.id))
        .filter((p) => (needle ? p.name.toLowerCase().includes(needle) : p.booked))
        .slice(0, 8);
    const pick = (p: TaggablePerson) => {
        router.post(url, { user_id: p.id }, { preserveScroll: true, preserveState: true });
        setQ('');
    };
    if (!open)
        return (
            <button
                type="button"
                className={`inline-flex items-center gap-1 rounded-full border border-dashed px-2.5 py-1 text-xs ${dark ? 'border-white/30 text-white/80 hover:text-white' : 'border-line text-muted hover:text-ink'}`}
                onClick={() => setOpen(true)}
            >
                <Icon name="plus" className="size-3" /> Identifier quelqu'un
            </button>
        );
    return (
        <div className="relative w-full sm:w-72">
            <input
                autoFocus
                value={q}
                onChange={(e) => setQ(e.target.value)}
                onKeyDown={(e) => e.key === 'Escape' && setOpen(false)}
                placeholder="Rechercher un adhérent…"
                className="field w-full text-ink"
            />
            <ul className="absolute bottom-full z-10 mb-1 max-h-64 w-full overflow-y-auto rounded-xl border border-line bg-surface-2 text-ink shadow-2xl">
                {matches.length === 0 && (
                    <li className="px-3 py-2 text-xs text-muted">
                        {needle
                            ? 'Personne de ce nom (ou ne souhaite pas être identifié).'
                            : 'Tape un nom pour chercher.'}
                    </li>
                )}
                {matches.map((p) => (
                    <li key={p.id}>
                        <button
                            type="button"
                            className="flex w-full items-center justify-between gap-2 px-3 py-2 text-left text-sm hover:bg-surface-3"
                            onClick={() => pick(p)}
                        >
                            <span className="truncate">{p.name}</span>
                            {p.booked && <span className="shrink-0 text-[11px] text-volt-text">Au cours</span>}
                        </button>
                    </li>
                ))}
            </ul>
        </div>
    );
}

type Upload = { name: string; progress: number; error?: string; done?: boolean };

// PhotoUploader sends the chosen photos one by one, each resized in the browser first, with its
// own progress bar.
export function PhotoUploader({
    url,
    data = {},
    label = 'Ajouter des photos',
    hint,
}: {
    url: string;
    data?: Record<string, string | number>;
    label?: string;
    hint?: ReactNode;
}) {
    const input = useRef<HTMLInputElement>(null);
    const [uploads, setUploads] = useState<Upload[]>([]);
    const busy = uploads.some((u) => !u.done && !u.error);

    const update = (i: number, change: Partial<Upload>) =>
        setUploads((list) => list.map((u, k) => (k === i ? { ...u, ...change } : u)));

    const send = async (files: File[]) => {
        setUploads(files.map((f) => ({ name: f.name, progress: 0 })));
        for (const [i, original] of files.entries()) {
            const file = await compressImage(original);
            const stop = await new Promise<boolean>((resolve) => {
                let refused = false;
                router.post(
                    url,
                    { ...data, files: [file] },
                    {
                        forceFormData: true,
                        preserveScroll: true,
                        preserveState: true,
                        onProgress: (p) => update(i, { progress: p?.percentage ?? 0 }),
                        onError: (errors) => update(i, { error: Object.values(errors)[0] ?? 'Envoi impossible' }),
                        onSuccess: (page) => {
                            const error = (page.flash as { error?: string } | undefined)?.error;
                            refused = !!error;
                            update(i, error ? { error } : { done: true, progress: 100 });
                        },
                        onFinish: () => resolve(refused),
                    },
                );
            });
            if (stop) {
                setUploads((list) => list.map((u, k) => (k > i ? { ...u, error: 'Non envoyée' } : u)));
                break;
            }
        }
        setTimeout(() => setUploads((list) => list.filter((u) => u.error)), 2500);
    };

    return (
        <div className="space-y-2">
            <input
                ref={input}
                type="file"
                accept="image/jpeg,image/png,image/webp,image/heic,image/heif"
                multiple
                className="hidden"
                onChange={(e) => {
                    const files = Array.from(e.target.files ?? []);
                    e.target.value = '';
                    if (files.length) send(files);
                }}
            />
            <button
                type="button"
                className="btn btn-primary btn-sm"
                disabled={busy}
                onClick={() => input.current?.click()}
            >
                <Icon name="plus" className="size-4" /> {busy ? 'Envoi en cours…' : label}
            </button>
            {hint && <p className="text-xs text-faint">{hint}</p>}
            {uploads.length > 0 && (
                <ul className="space-y-1.5">
                    {uploads.map((u, i) => (
                        <li key={i} className="text-xs">
                            <div className="flex justify-between gap-2">
                                <span className="truncate text-muted">{u.name}</span>
                                <span className={u.error ? 'text-danger' : 'text-muted'}>
                                    {u.error ?? (u.done ? 'Envoyée' : `${Math.round(u.progress)} %`)}
                                </span>
                            </div>
                            {!u.error && (
                                <div className="mt-1 h-1 overflow-hidden rounded-full bg-surface-3">
                                    <div
                                        className="h-full bg-volt transition-all"
                                        style={{ width: `${u.done ? 100 : u.progress}%` }}
                                    />
                                </div>
                            )}
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}

export interface GalleryFilters {
    jour?: string;
    type?: number | null;
    mes?: boolean;
}

// GalleryFilterBar chooses a day and a class type; apply receives the filters to change.
export function GalleryFilterBar({
    filters,
    types,
    apply,
}: {
    filters: GalleryFilters;
    types: ClassType[];
    apply: (patch: GalleryFilters) => void;
}) {
    return (
        <div className="mb-4 flex flex-wrap items-center gap-2">
            <input
                type="date"
                className="field w-auto"
                value={filters.jour ?? ''}
                onChange={(e) => apply({ jour: e.target.value || undefined })}
                aria-label="Jour"
            />
            <select
                className="field w-auto"
                value={filters.type ?? ''}
                onChange={(e) => apply({ type: e.target.value ? Number(e.target.value) : undefined })}
                aria-label="Type de cours"
            >
                <option value="">Toute la journée</option>
                {types.map((t) => (
                    <option key={t.id} value={t.id}>
                        {t.name}
                    </option>
                ))}
            </select>
            {(filters.jour || filters.type) && (
                <button
                    type="button"
                    className="btn btn-sm"
                    onClick={() => apply({ jour: undefined, type: undefined })}
                >
                    <Icon name="x" className="size-4" /> Tout voir
                </button>
            )}
        </div>
    );
}

// GroupedGallery shows photos under a heading per day and class type; the lightbox goes through
// all of them.
export function GroupedGallery({
    media,
    actions,
    staff,
    onPick,
}: {
    media: MediaItem[];
    actions?: MediaActions;
    staff?: boolean;
    onPick?: (m: MediaItem) => void;
}) {
    const [open, setOpen] = useState<number | null>(null);
    return (
        <div className="space-y-6">
            {groupMedia(media).map((g) => (
                <section key={g.key}>
                    <div className="mb-2 flex items-baseline justify-between gap-2">
                        <h2 className="h-display text-xl first-letter:uppercase">{g.label}</h2>
                        {onPick && (
                            <button
                                type="button"
                                className="shrink-0 text-xs font-semibold whitespace-nowrap text-volt-text"
                                onClick={() => onPick(g.items[0])}
                            >
                                Ce jour-là →
                            </button>
                        )}
                    </div>
                    <ul className="grid grid-cols-3 gap-1.5 sm:grid-cols-4 lg:grid-cols-6">
                        {g.items.map((m) => (
                            <li key={m.id}>
                                <MediaThumb media={m} onClick={() => setOpen(media.indexOf(m))} staff={staff} />
                            </li>
                        ))}
                    </ul>
                </section>
            ))}
            {open !== null && <Lightbox media={media} index={open} onIndex={setOpen} actions={actions} />}
        </div>
    );
}
