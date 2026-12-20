import { Form } from '@inertiajs/react';

export default function Create() {
    return (
        <main className="flex min-h-screen items-center justify-center bg-zinc-950 px-6 text-zinc-100 scheme-dark">
            <div className="w-full max-w-sm">
                <h1 className="mb-6 text-xl font-semibold">ログイン</h1>

                <Form action="/login" method="post" resetOnError={['password']} noValidate className="grid gap-5">
                    {({ errors, processing }) => (
                        <>
                            <div className="grid gap-1.5">
                                <label htmlFor="email" className="text-sm font-medium">
                                    メールアドレス
                                </label>
                                <input
                                    id="email"
                                    type="email"
                                    name="email"
                                    autoComplete="username"
                                    autoFocus
                                    aria-invalid={Boolean(errors.email)}
                                    aria-describedby={errors.email ? 'email-error' : undefined}
                                    className="rounded-md border border-zinc-600 bg-zinc-900 px-3 py-2 aria-invalid:border-red-400"
                                />
                                {errors.email && (
                                    <p id="email-error" role="alert" className="text-sm text-red-400">
                                        {errors.email}
                                    </p>
                                )}
                            </div>

                            <div className="grid gap-1.5">
                                <label htmlFor="password" className="text-sm font-medium">
                                    パスワード
                                </label>
                                <input
                                    id="password"
                                    type="password"
                                    name="password"
                                    autoComplete="current-password"
                                    aria-invalid={Boolean(errors.password)}
                                    aria-describedby={errors.password ? 'password-error' : undefined}
                                    className="rounded-md border border-zinc-600 bg-zinc-900 px-3 py-2 aria-invalid:border-red-400"
                                />
                                {errors.password && (
                                    <p id="password-error" role="alert" className="text-sm text-red-400">
                                        {errors.password}
                                    </p>
                                )}
                            </div>

                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-zinc-100 px-4 py-2 font-medium text-zinc-900 hover:bg-zinc-300 disabled:opacity-50"
                            >
                                ログイン
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </main>
    );
}
