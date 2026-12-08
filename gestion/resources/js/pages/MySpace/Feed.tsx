import { Link } from '@inertiajs/react';

import MemberLayout from '@/layouts/MemberLayout';
import { relative } from '@/lib/format';
import type { FeedPost } from '@/lib/types';
import { Badge, Empty } from '@/lib/ui';

export default function MemberFeed({ posts }: { posts: FeedPost[] }) {
    return (
        <MemberLayout title="Actus">
            <h1 className="h-display mb-4 text-4xl">Actus de la box</h1>
            <div className="space-y-3">
                {posts.length === 0 && <Empty>Pas d'actu pour l'instant.</Empty>}
                {posts.map((p) => (
                    <Link key={p.id} href={`/espace/actus/${p.id}`} className="card block p-4 hover:border-volt-text">
                        <div className="mb-1 flex items-center gap-2 text-xs text-muted">
                            {p.pinned && <Badge tone="volt">Épinglé</Badge>}
                            {relative(p.created_at)}
                        </div>
                        <h2 className="h-display text-2xl">{p.title}</h2>
                        <p className="mt-1 line-clamp-3 text-sm whitespace-pre-line text-muted">{p.body}</p>
                    </Link>
                ))}
            </div>
        </MemberLayout>
    );
}
