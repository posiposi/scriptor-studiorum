import { Form, Link } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';

export default function Create() {
    return (
        <AppLayout title="カテゴリの登録">
            <Form action="/categories" method="post" noValidate className="grid max-w-md gap-5">
                {({ errors, processing }) => (
                    <>
                        <div className="grid gap-1.5">
                            <label htmlFor="name" className="text-sm font-medium">
                                カテゴリ名
                            </label>
                            <input
                                id="name"
                                type="text"
                                name="name"
                                autoComplete="off"
                                autoFocus
                                aria-invalid={Boolean(errors.name)}
                                aria-describedby={errors.name ? 'name-error' : undefined}
                                className="rounded-md border border-zinc-600 bg-zinc-900 px-3 py-2 aria-invalid:border-red-400"
                            />
                            {errors.name && (
                                <p id="name-error" role="alert" className="text-sm text-red-400">
                                    {errors.name}
                                </p>
                            )}
                        </div>

                        <div className="flex items-center gap-4">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-zinc-100 px-4 py-2 font-medium text-zinc-900 hover:bg-zinc-300 disabled:opacity-50"
                            >
                                登録
                            </button>
                            <Link href="/categories" className="text-sm text-zinc-400 hover:text-zinc-100">
                                キャンセル
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
