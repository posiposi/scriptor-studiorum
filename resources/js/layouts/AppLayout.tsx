import { Form, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { SharedProps } from '../types';

const navigation = [
    { href: '/', label: 'ダッシュボード' },
    { href: '/study-records', label: '学習記録' },
    { href: '/categories', label: 'カテゴリ' },
];

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const { props, url } = usePage<SharedProps>();

    return (
        <div className="min-h-screen bg-zinc-950 text-zinc-100 scheme-dark">
            <header className="flex flex-wrap items-center justify-between gap-x-4 gap-y-3 border-b border-zinc-800 bg-zinc-900 px-6 py-4">
                <nav className="flex items-center gap-4 text-sm">
                    {navigation.map((item) => {
                        const current = item.href === '/' ? url.split('?')[0] === '/' : url.startsWith(item.href);

                        return (
                            <Link
                                key={item.href}
                                href={item.href}
                                aria-current={current ? 'page' : undefined}
                                className="whitespace-nowrap text-zinc-400 hover:text-zinc-100 aria-[current=page]:font-semibold aria-[current=page]:text-zinc-100"
                            >
                                {item.label}
                            </Link>
                        );
                    })}
                </nav>

                <div className="flex items-center gap-4 text-sm">
                    <span className="whitespace-nowrap">{props.user?.name}</span>
                    <Form action="/logout" method="delete">
                        <button
                            type="submit"
                            className="whitespace-nowrap rounded-md border border-zinc-600 px-3 py-1.5 hover:bg-zinc-800"
                        >
                            ログアウト
                        </button>
                    </Form>
                </div>
            </header>

            <main className="mx-auto grid max-w-3xl gap-6 px-6 py-8">
                <h1 className="text-lg font-semibold">{title}</h1>
                {children}
            </main>
        </div>
    );
}
