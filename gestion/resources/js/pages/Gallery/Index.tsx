import { router } from '@inertiajs/react';

import { GalleryFilterBar, GroupedGallery, type GalleryFilters } from '@/components/Media';
import AppLayout from '@/layouts/AppLayout';
import type { ClassType, MediaItem, Paginated } from '@/lib/types';
import { Card, Empty, PageHeader, Pagination } from '@/lib/ui';

interface Props {
    media: Paginated<MediaItem>;
    types: ClassType[];
    filters: GalleryFilters;
}

// The team's gallery: every photo of the box, newest first, those kept for the team included.
export default function Gallery({ media, types, filters }: Props) {
    const apply = (patch: GalleryFilters) =>
        router.get(
            '/galerie',
            { ...filters, page: undefined, ...patch },
            { preserveState: true, preserveScroll: true, replace: true },
        );

    return (
        <AppLayout title="Galerie">
            <PageHeader title="Galerie" subtitle="Les photos des cours et des WODs, par jour et par type de cours." />
            <GalleryFilterBar filters={filters} types={types} apply={apply} />
            <Card padded={false}>
                <div className="p-4">
                    {media.data.length === 0 ? (
                        <Empty>Aucune photo pour ces critères. Ajoute-les depuis la page d’un cours.</Empty>
                    ) : (
                        <GroupedGallery
                            media={media.data}
                            staff
                            onPick={
                                filters.jour
                                    ? undefined
                                    : (m) => apply({ jour: m.date.slice(0, 10), type: m.class_type_id ?? undefined })
                            }
                            actions={{
                                deleteUrl: (m) => `/medias/${m.id}`,
                                untagUrl: (tag) => `/identifications/${tag.id}`,
                                canUntag: () => true,
                            }}
                        />
                    )}
                </div>
                <Pagination page={media} />
            </Card>
        </AppLayout>
    );
}
