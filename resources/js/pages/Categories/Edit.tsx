import { Form, Link } from '@inertiajs/react';

import CategoryFields from '../../components/CategoryFields';
import AppLayout from '../../layouts/AppLayout';

interface Props {
    category: {
        id: string;
        name: string;
    };
}

export default function Edit({ category }: Props) {
    return (
        <AppLayout title="カテゴリの編集">
            <Form action={`/categories/${category.id}`} method="put" noValidate className="grid max-w-md gap-5">
                {({ errors, processing }) => (
                    <>
                        <CategoryFields defaultName={category.name} error={errors.name} />

                        <div className="flex items-center gap-4">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-zinc-100 px-4 py-2 font-medium text-zinc-900 hover:bg-zinc-300 disabled:opacity-50"
                            >
                                保存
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
