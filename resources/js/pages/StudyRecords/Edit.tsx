import { Form, Link } from '@inertiajs/react';

import StudyRecordFields, { type CategoryOption, type StudyRecordValues } from '../../components/StudyRecordFields';
import AppLayout from '../../layouts/AppLayout';

interface Props {
    studyRecord: StudyRecordValues & { id: string };
    categories: CategoryOption[];
    today: string;
}

export default function Edit({ studyRecord, categories, today }: Props) {
    return (
        <AppLayout title="学習記録の編集">
            <Form action={`/study-records/${studyRecord.id}`} method="put" noValidate className="grid max-w-md gap-5">
                {({ errors, processing }) => (
                    <>
                        <StudyRecordFields
                            categories={categories}
                            today={today}
                            defaults={studyRecord}
                            errors={errors}
                        />

                        <div className="flex items-center gap-4">
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-zinc-100 px-4 py-2 font-medium text-zinc-900 hover:bg-zinc-300 disabled:opacity-50"
                            >
                                保存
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
