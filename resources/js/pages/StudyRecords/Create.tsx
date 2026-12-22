import { Form, Link } from '@inertiajs/react';

import StudyRecordFields, { type CategoryOption } from '../../components/StudyRecordFields';
import AppLayout from '../../layouts/AppLayout';

interface Props {
    categories: CategoryOption[];
    today: string;
}

export default function Create({ categories, today }: Props) {
    if (categories.length === 0) {
        return (
            <AppLayout title="学習記録の登録">
                <div className="grid gap-4 text-sm text-zinc-400">
                    <p>学習記録を登録するには分野となるカテゴリが必要です。先にカテゴリを登録してください。</p>
                    <div>
                        <Link
                            href="/categories/create"
                            className="inline-block rounded-md bg-zinc-100 px-4 py-2 font-medium text-zinc-900 hover:bg-zinc-300"
                        >
                            カテゴリを登録
                        </Link>
                    </div>
                </div>
            </AppLayout>
        );
    }

    return (
        <AppLayout title="学習記録の登録">
            <Form action="/study-records" method="post" noValidate className="grid max-w-md gap-5">
                {({ errors, processing }) => (
                    <>
                        <StudyRecordFields
                            categories={categories}
                            today={today}
                            defaults={{ name: '', studied_on: today, duration_minutes: '', category_id: '', memo: '' }}
                            errors={errors}
                        />

                        <div className="flex items-center gap-4">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-zinc-100 px-4 py-2 font-medium text-zinc-900 hover:bg-zinc-300 disabled:opacity-50"
                            >
                                登録
                            </button>
                            <Link href="/study-records" className="text-sm text-zinc-400 hover:text-zinc-100">
                                キャンセル
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
