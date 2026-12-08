import { Link, router } from '@inertiajs/react';

import { GalleryFilterBar, GroupedGallery, memberMediaActions, type GalleryFilters } from '@/components/Media';
import MemberLayout from '@/layouts/MemberLayout';
import type { ClassType, MediaItem, Paginated } from '@/lib/types';
import { Card, Empty, Pagination, Tabs } from '@/lib/ui';

interface Props {
    media: Paginated<MediaItem>;
    types: ClassType[];
    filters: GalleryFilters;
    me: number;
}

// The members' gallery: the box's photos they may see, or only those they are tagged in.
export default function MyGallery({ media, types, filters, me }: Props) {
    const apply = (patch: GalleryFilters) =>
        router.get(
            '/espace/galerie',
            { ...filters, mes: filters.mes || undefined, page: undefined, ...patch },
            { preserveState: true, preserveScroll: true, replace: true },
        );

    return (
        <MemberLayout title="Galerie">
            <h1 className="h-display mb-4 text-4xl">Galerie</h1>
            <Tabs
                current={filters.mes ? 'mine' : 'all'}
                tabs={[
                    { key: 'all', label: 'Toutes les photos', href: '/espace/galerie' },
                    { key: 'mine', label: 'Mes photos', href: '/espace/galerie?mes=1' },
                ]}
            />
            <GalleryFilterBar filters={filters} types={types} apply={apply} />
            <Card padded={false}>
                <div className="p-4">
                    {media.data.length === 0 ? (
                        <Empty>
                            {filters.mes ? (
                                <>
                                    Personne ne t’a encore identifié(e) sur une photo.
                                    <br />
                                    <Link href="/espace/compte" className="text-volt-text">
                                        Gérer mes préférences →
                                    </Link>
                                </>
                            ) : (
                                'Pas encore de photo pour ces critères.'
                            )}
                        </Empty>
                    ) : (
                        <GroupedGallery
                            media={media.data}
                            actions={memberMediaActions(me)}
                            onPick={
                                filters.jour
                                    ? undefined
                                    : (m) => apply({ jour: m.date.slice(0, 10), type: m.class_type_id ?? undefined })
                            }
                        />
                    )}
                </div>
                <Pagination page={media} />
            </Card>
        </MemberLayout>
    );
}
