import { router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';

import CommTabs from '@/components/CommTabs';
import AppLayout from '@/layouts/AppLayout';
import { fullName, relative } from '@/lib/format';
import type { FeedPost, SharedProps } from '@/lib/types';
import { Badge, Empty, Field, Icon, Modal, PageHeader } from '@/lib/ui';

export default function Feed({ posts }: { posts: FeedPost[] }) {
    const { auth } = usePage<SharedProps>().props;
    const [editing, setEditing] = useState<FeedPost | 'new' | null>(null);
    return (
        <AppLayout title="Feed">
            <PageHeader
                title="Feed de la box"
                subtitle="Les actus affichées aux adhérents : fermetures, événements, nouveautés."
                actions={
                    <button className="btn btn-primary" onClick={() => setEditing('new')}>
                        <Icon name="plus" className="size-4" /> Publier
                    </button>
                }
            />
            {auth.user!.is_admin && <CommTabs current="feed" />}
            <div className="mx-auto max-w-2xl space-y-4">
                {posts.length === 0 && <Empty>Rien de publié pour l'instant.</Empty>}
                {posts.map((p) => (
                    <article key={p.id} className={`card p-5 ${p.published ? '' : 'border-dashed opacity-70'}`}>
                        <div className="mb-2 flex flex-wrap items-center gap-2">
                            {p.pinned && <Badge tone="volt">Épinglé</Badge>}
                            {!p.published && <Badge tone="warn">Brouillon</Badge>}
                            {p.notify_members && p.published && <Badge tone="info">Envoyé par e-mail</Badge>}
                            <span className="text-xs text-muted">
                                {p.author ? fullName(p.author) : ''} · {relative(p.created_at)}
                            </span>
                        </div>
                        <h2 className="h-display text-2xl">{p.title}</h2>
                        <p className="mt-2 text-sm whitespace-pre-line text-muted">{p.body}</p>
                        <div className="mt-4 flex gap-2">
                            <button className="btn btn-sm" onClick={() => setEditing(p)}>
                                <Icon name="edit" className="size-3.5" /> Modifier
                            </button>
                            <button className="btn btn-sm btn-danger" onClick={() => confirm('Supprimer cette publication ?') && router.delete(`/feed/${p.id}`, { preserveScroll: true })}>
                                Supprimer
                            </button>
                        </div>
                    </article>
                ))}
            </div>
            <Modal open={editing !== null} onClose={() => setEditing(null)} title={editing === 'new' ? 'Nouvelle publication' : 'Modifier'}>
                {editing !== null && <PostForm post={editing === 'new' ? undefined : editing} onDone={() => setEditing(null)} />}
            </Modal>
        </AppLayout>
    );
}

function PostForm({ post, onDone }: { post?: FeedPost; onDone: () => void }) {
    const form = useForm({ title: post?.title ?? '', body: post?.body ?? '', pinned: post?.pinned ?? false, published: post?.published ?? true, notify_members: post?.notify_members ?? false });
    return (
        <form
            onSubmit={(e) => {
                e.preventDefault();
                if (post) form.put(`/feed/${post.id}`, { preserveScroll: true, onSuccess: onDone });
                else form.post('/feed', { onSuccess: onDone });
            }}
            className="space-y-3"
        >
            <Field label="Titre" error={form.errors.title}>
                <input className="field" value={form.data.title} onChange={(e) => form.setData('title', e.target.value)} required autoFocus />
            </Field>
            <Field label="Texte" error={form.errors.body}>
                <textarea className="field" rows={6} value={form.data.body} onChange={(e) => form.setData('body', e.target.value)} required />
            </Field>
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={form.data.published} onChange={(e) => form.setData('published', e.target.checked)} className="accent-[#d8ff3e]" /> Publié
            </label>
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={form.data.pinned} onChange={(e) => form.setData('pinned', e.target.checked)} className="accent-[#d8ff3e]" /> Épingler en haut du feed
            </label>
            <label className="flex items-center gap-2 text-sm">
                <input type="checkbox" checked={form.data.notify_members} onChange={(e) => form.setData('notify_members', e.target.checked)} className="accent-[#d8ff3e]" /> Prévenir les adhérents actifs par e-mail
            </label>
            <div className="flex justify-end">
                <button className="btn btn-primary" disabled={form.processing}>
                    Enregistrer
                </button>
            </div>
        </form>
    );
}
