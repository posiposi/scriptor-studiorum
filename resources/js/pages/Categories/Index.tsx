import { Form, Link } from '@inertiajs/react';

import CategoryFields from '../../components/CategoryFields';
import AppLayout from '../../layouts/AppLayout';

interface Category {
    id: string;
    name: string;
}

interface Props {
    categories: Category[];
    errors: { category?: string };
}

export default function Index({ categories, errors }: Props) {
    return (
        <AppLayout title="カテゴリ">
            <Form action="/categories" method="post" resetOnSuccess noValidate className="grid max-w-md gap-5">
                {({ errors, processing }) => (
                    <>
                        <CategoryFields error={errors.name} />

                        <div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-zinc-100 px-4 py-2 font-medium text-zinc-900 hover:bg-zinc-300 disabled:opacity-50"
                            >
                                登録
                            </button>
                        </div>
                    </>
                )}
            </Form>
            {errors.category && (
                <p role="alert" className="text-sm text-red-400">
                    {errors.category}
                </p>
            )}
            {categories.length === 0 ? (
                <p className="text-sm text-zinc-400">カテゴリはまだありません。</p>
            ) : (
                <ul className="divide-y divide-zinc-800 rounded-md border border-zinc-800">
                    {categories.map((category) => (
                        <li
                            key={category.id}
                            className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 px-4 py-3"
                        >
                            <span className="break-all">{category.name}</span>
                            <div className="flex gap-4 text-sm">
                                <Link href={`/categories/${category.id}`} className="text-zinc-400 hover:text-zinc-100">
                                    編集
                                </Link>
                                <Link
                                    href={`/categories/${category.id}`}
                                    method="delete"
                                    as="button"
                                    onBefore={() => confirm(`「${category.name}」を削除しますか？`)}
                                    className="cursor-pointer text-red-400 hover:text-red-300"
                                >
                                    削除
                                </Link>
                            </div>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
