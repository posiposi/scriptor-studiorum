import { Link } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';

interface Category {
    id: string;
    name: string;
}

interface Props {
    categories: Category[];
}

export default function Index({ categories }: Props) {
    return (
        <AppLayout title="カテゴリ">
            <div>
                <Link
                    href="/categories/create"
                    className="inline-block rounded-md bg-zinc-100 px-4 py-2 text-sm font-medium text-zinc-900 hover:bg-zinc-300"
                >
                    カテゴリを登録
                </Link>
            </div>
            {categories.length === 0 ? (
                <p className="text-sm text-zinc-400">カテゴリはまだありません。</p>
            ) : (
                <ul className="divide-y divide-zinc-800 rounded-md border border-zinc-800">
                    {categories.map((category) => (
                        <li key={category.id} className="px-4 py-3">
                            {category.name}
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
