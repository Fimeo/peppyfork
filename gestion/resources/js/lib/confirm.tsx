import { useEffect, useState } from 'react';
import { Modal } from '@/lib/ui';

type Question = { message: string; title?: string; confirm?: string; danger?: boolean };
type Pending = Question & { resolve: (ok: boolean) => void };

let show: ((q: Pending) => void) | null = null;

// A question that removes or cancels something reads as one, with a red button.
const destructive = /^(Supprimer|Annuler|Effacer|Retirer|Remplacer|Marquer ce paiement comme remboursé)/;

// ask opens the app's confirmation dialog and resolves to whether the person confirmed.
export function ask(question: string | Question): Promise<boolean> {
    const q = typeof question === 'string' ? { message: question } : question;
    return new Promise((resolve) => {
        if (!show) return resolve(window.confirm(q.message));
        show({ danger: destructive.test(q.message), ...q, resolve });
    });
}

// ConfirmHost renders the dialog ask opens; each layout mounts it once.
export function ConfirmHost() {
    const [pending, setPending] = useState<Pending | null>(null);
    useEffect(() => {
        show = setPending;
        return () => {
            show = null;
        };
    }, []);
    if (!pending) return null;
    const answer = (ok: boolean) => {
        pending.resolve(ok);
        setPending(null);
    };
    return (
        <Modal open onClose={() => answer(false)} title={pending.title ?? 'Confirmer'}>
            <p className="text-sm whitespace-pre-line">{pending.message}</p>
            <div className="mt-5 flex justify-end gap-2">
                <button type="button" className="btn" onClick={() => answer(false)}>
                    Retour
                </button>
                <button
                    type="button"
                    autoFocus
                    className={`btn ${pending.danger ? 'btn-danger' : 'btn-primary'}`}
                    onClick={() => answer(true)}
                >
                    {pending.confirm ?? 'Confirmer'}
                </button>
            </div>
        </Modal>
    );
}
