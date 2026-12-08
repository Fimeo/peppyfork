import { Form, Head, usePage } from '@inertiajs/react';

import type { SharedProps } from '@/lib/types';

export default function Login() {
    const { name } = usePage<SharedProps>().props;
    return (
        <div className="flex min-h-dvh items-center justify-center px-5 py-10">
            <Head title="Connexion" />
            <div className="w-full max-w-sm">
                <div className="mb-8 text-center">
                    <div className="h-display mx-auto mb-4 flex size-14 items-center justify-center rounded-2xl bg-volt text-3xl text-volt-ink">B</div>
                    <h1 className="h-display text-4xl">{name}</h1>
                    <p className="mt-1 text-sm text-muted">Espace gérants, admins et coachs</p>
                </div>
                <Form action="/connexion" method="post" resetOnError={['password']} className="card space-y-4 p-5">
                    {({ errors, processing }) => (
                        <>
                            <label className="block">
                                <span className="label">E-mail</span>
                                <input name="email" type="email" autoComplete="username" required autoFocus className="field" />
                                {errors.email && <span className="mt-1 block text-xs text-danger">{errors.email}</span>}
                            </label>
                            <label className="block">
                                <span className="label">Mot de passe</span>
                                <input name="password" type="password" autoComplete="current-password" required className="field" />
                                {errors.password && <span className="mt-1 block text-xs text-danger">{errors.password}</span>}
                            </label>
                            <label className="flex items-center gap-2 text-sm text-muted">
                                <input type="checkbox" name="remember" value="1" className="accent-volt-text" /> Rester connecté
                            </label>
                            <button className="btn btn-primary w-full py-3" disabled={processing}>
                                Se connecter
                            </button>
                        </>
                    )}
                </Form>
                <p className="mt-6 text-center text-xs text-faint">
                    Démo : gerant@demo.fr · accueil@demo.fr · coach@demo.fr — mot de passe <span className="text-muted">demo1234</span>
                </p>
            </div>
        </div>
    );
}
