import { router } from '@inertiajs/react';
import { useState } from 'react';

import { Lightbox, MediaThumb, PhotoUploader, type MediaActions } from '@/components/Media';
import type { MediaItem, TaggablePerson } from '@/lib/types';
import { Empty, Icon } from '@/lib/ui';
import { ask } from '@/lib/confirm';

// What the photos belong to: a class (photos of the session) or a WOD (demos, the whiteboard).
export type MediaOwner = { class_id: number } | { workout_id: number };

// MediaManager lets the team add photos to a class or a WOD and arrange them: caption, who sees
// them, order, deletion, and on a class the people tagged (people: who may be tagged, those
// booked first).
export default function MediaManager({
    owner,
    media,
    people,
}: {
    owner: MediaOwner;
    media: MediaItem[];
    people?: TaggablePerson[];
}) {
    const [open, setOpen] = useState<number | null>(null);
    const isClass = 'class_id' in owner;
    const actions: MediaActions = {
        deleteUrl: (m) => `/medias/${m.id}`,
        untagUrl: (tag) => `/identifications/${tag.id}`,
        canUntag: () => true,
        tagUrl: isClass ? (m) => `/medias/${m.id}/identifications` : undefined,
        people,
    };
    const save = (m: MediaItem, change: Partial<Pick<MediaItem, 'caption' | 'visibility'>>) =>
        router.put(
            `/medias/${m.id}`,
            { caption: m.caption, visibility: m.visibility, ...change },
            { preserveScroll: true, preserveState: true },
        );
    const move = (m: MediaItem, position: number) =>
        router.put(`/medias/${m.id}/position`, { position }, { preserveScroll: true, preserveState: true });
    const remove = (m: MediaItem) =>
        ask('Supprimer cette photo ?').then(
            (ok) => ok && router.delete(`/medias/${m.id}`, { preserveScroll: true, preserveState: true }),
        );

    return (
        <div className="space-y-3">
            <PhotoUploader
                url="/medias"
                data={owner}
                hint={
                    isClass
                        ? 'Les photos sont réduites avant envoi. Visibles par les adhérents, sauf si tu les réserves à l’équipe.'
                        : 'Démos de mouvements, photo du tableau… visibles par les adhérents quand la séance leur est publiée.'
                }
            />
            {media.length === 0 ? (
                <Empty>Pas encore de photo.</Empty>
            ) : (
                <ul className="grid grid-cols-2 gap-3 sm:grid-cols-4 xl:grid-cols-6">
                    {media.map((m, i) => (
                        <li key={m.id} className="min-w-0 space-y-1.5">
                            <MediaThumb media={m} onClick={() => setOpen(i)} staff />
                            <input
                                className="field py-1 text-xs"
                                defaultValue={m.caption}
                                key={`${m.id}-${m.caption}`}
                                placeholder="Légende…"
                                maxLength={500}
                                onBlur={(e) => e.target.value !== m.caption && save(m, { caption: e.target.value })}
                                onKeyDown={(e) => e.key === 'Enter' && e.currentTarget.blur()}
                            />
                            <div className="flex flex-wrap items-center justify-between gap-1">
                                <button
                                    type="button"
                                    className={`btn btn-sm px-2 text-[11px] ${m.visibility === 'staff' ? 'text-info' : ''}`}
                                    title="Qui voit cette photo"
                                    onClick={() =>
                                        save(m, { visibility: m.visibility === 'staff' ? 'members' : 'staff' })
                                    }
                                >
                                    <Icon name={m.visibility === 'staff' ? 'lock' : 'eye'} className="size-3.5" />
                                    {m.visibility === 'staff' ? 'Équipe' : 'Adhérents'}
                                </button>
                                <span className="flex gap-1">
                                    <button
                                        type="button"
                                        className="btn btn-sm px-1.5"
                                        disabled={i === 0}
                                        onClick={() => move(m, i - 1)}
                                        aria-label="Avancer"
                                    >
                                        <Icon name="chevronLeft" className="size-3.5" />
                                    </button>
                                    <button
                                        type="button"
                                        className="btn btn-sm px-1.5"
                                        disabled={i === media.length - 1}
                                        onClick={() => move(m, i + 1)}
                                        aria-label="Reculer"
                                    >
                                        <Icon name="chevronRight" className="size-3.5" />
                                    </button>
                                    {m.can_delete && (
                                        <button
                                            type="button"
                                            className="btn btn-sm px-1.5 text-danger"
                                            onClick={() => remove(m)}
                                            aria-label="Supprimer"
                                        >
                                            <Icon name="trash" className="size-3.5" />
                                        </button>
                                    )}
                                </span>
                            </div>
                            {m.tags.length > 0 && (
                                <div className="truncate text-[11px] text-muted">
                                    {m.tags.map((t) => t.name).join(', ')}
                                </div>
                            )}
                        </li>
                    ))}
                </ul>
            )}
            {open !== null && <Lightbox media={media} index={open} onIndex={setOpen} actions={actions} />}
        </div>
    );
}
