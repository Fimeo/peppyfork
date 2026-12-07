import { Link } from '@inertiajs/react';

import MemberLayout from '@/layouts/MemberLayout';
import { fullName, relative } from '@/lib/format';
import type { FeedPost } from '@/lib/types';
import { Icon } from '@/lib/ui';

export default function MemberPost({ post }: { post: FeedPost }) {
    return (
        <MemberLayout title={post.title}>
            <Link
                href="/espace/actus"
                className="mb-3 inline-flex items-center gap-1 text-sm text-muted hover:text-ink"
            >
                <Icon name="chevronLeft" className="size-4" /> Actus
            </Link>
            <article className="card p-5">
                <div className="mb-2 text-xs text-muted">
                    {post.author ? `${fullName(post.author)} · ` : ''}
                    {relative(post.created_at)}
                </div>
                <h1 className="h-display text-3xl">{post.title}</h1>
                <p className="mt-3 text-sm whitespace-pre-line">{post.body}</p>
            </article>
        </MemberLayout>
    );
}
