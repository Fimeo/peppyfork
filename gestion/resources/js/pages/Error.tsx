import { Head, Link } from '@inertiajs/react';

interface Props {
    error: { status: number; message: string };
}

const messages: Record<number, string> = {
    403: "Tu n'as pas accès à cette page.",
    404: 'Cette page est introuvable.',
    419: 'La session a expiré, recharge la page.',
    500: 'Une erreur est survenue.',
    503: 'Service momentanément indisponible.',
};

export default function Error({ error }: Props) {
    return (
        <div className="flex min-h-dvh flex-col items-center justify-center gap-4 px-6 text-center">
            <Head title={String(error.status)} />
            <div className="h-display text-8xl text-volt-text">{error.status}</div>
            <p className="text-muted">{messages[error.status] ?? error.message}</p>
            <Link href="/" className="btn btn-primary">
                Retour au tableau de bord
            </Link>
        </div>
    );
}
