import { Form, Link } from '@inertiajs/react';
import { useRef } from 'react';

import Pagination from '../../components/Pagination';
import StudyRecordFields, { type CategoryOption } from '../../components/StudyRecordFields';
import AppLayout from '../../layouts/AppLayout';
import type { Paginator } from '../../types/pagination';

interface StudyRecord {
    id: string;
    name: string;
    studied_on: string;
    duration_minutes: number;
    category_name: string;
    memo: string;
}

interface Props {
    studyRecords: Paginator<StudyRecord>;
    categories: CategoryOption[];
    today: string;
}

function formatDuration(minutes: number) {
    const hours = Math.floor(minutes / 60);
    const rest = minutes % 60;
    if (hours === 0) {
        return `${rest}分`;
    }

    return rest === 0 ? `${hours}時間` : `${hours}時間${rest}分`;
}

function StoreForm({
    categories,
    today,
    onSuccess,
}: {
    categories: CategoryOption[];
    today: string;
    onSuccess: () => void;
}) {
    if (categories.length === 0) {
        return (
            <div className="grid gap-4 text-sm text-zinc-400">
                <p>学習記録を登録するには分野となるカテゴリが必要です。先にカテゴリを登録してください。</p>
                <div>
                    <Link
                        href="/categories"
                        className="inline-block rounded-md bg-zinc-100 px-4 py-2 font-medium text-zinc-900 hover:bg-zinc-300"
                    >
                        カテゴリを登録
                    </Link>
                </div>
            </div>
        );
    }

    return (
        <Form
            action="/study-records"
            method="post"
            resetOnSuccess
            onSuccess={onSuccess}
            noValidate
            className="grid gap-5"
        >
            {({ errors, processing }) => (
                <>
                    <StudyRecordFields
                        categories={categories}
                        today={today}
                        defaults={{ name: '', studied_on: today, duration_minutes: '', category_id: '', memo: '' }}
                        errors={errors}
                    />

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
    );
}

function StoreDialog({ categories, today }: { categories: CategoryOption[]; today: string }) {
    const dialogRef = useRef<HTMLDialogElement>(null);

    function open() {
        dialogRef.current?.showModal();
        // StudyRecordFields の autoFocus は描画時にしか効かず、閉じたダイアログ内では無効なため
        document.getElementById('name')?.focus();
    }

    function close() {
        dialogRef.current?.close();
    }

    return (
        <div className="flex justify-end">
            <button
                type="button"
                onClick={open}
                aria-label="学習記録を登録"
                title="学習記録を登録"
                aria-haspopup="dialog"
                className="rounded-md bg-zinc-100 p-2 text-zinc-900 hover:bg-zinc-300"
            >
                <svg
                    xmlns="http://www.w3.org/2000/svg"
                    viewBox="0 0 24 24"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth={2}
                    strokeLinecap="round"
                    aria-hidden="true"
                    className="size-5"
                >
                    <path d="M12 5v14M5 12h14" />
                </svg>
            </button>
            <dialog
                ref={dialogRef}
                aria-labelledby="store-dialog-title"
                className="m-auto w-full max-w-md rounded-lg border border-zinc-700 bg-zinc-900 p-6 text-zinc-100 backdrop:bg-black/60"
            >
                <div className="mb-5 flex items-center justify-between gap-4">
                    <h2 id="store-dialog-title" className="text-lg font-semibold">
                        学習記録を登録
                    </h2>
                    <button
                        type="button"
                        onClick={close}
                        aria-label="閉じる"
                        className="rounded-md p-1 text-zinc-400 hover:bg-zinc-800 hover:text-zinc-100"
                    >
                        <svg
                            xmlns="http://www.w3.org/2000/svg"
                            viewBox="0 0 24 24"
                            fill="none"
                            stroke="currentColor"
                            strokeWidth={2}
                            strokeLinecap="round"
                            aria-hidden="true"
                            className="size-5"
                        >
                            <path d="M6 6l12 12M18 6L6 18" />
                        </svg>
                    </button>
                </div>
                <StoreForm categories={categories} today={today} onSuccess={close} />
            </dialog>
        </div>
    );
}

export default function Index({ studyRecords, categories, today }: Props) {
    return (
        <AppLayout title="学習記録">
            <StoreDialog categories={categories} today={today} />
            {studyRecords.total === 0 ? (
                <p className="text-sm text-zinc-400">学習記録はまだありません。</p>
            ) : studyRecords.data.length === 0 ? (
                <div className="flex flex-wrap items-center gap-4 text-sm text-zinc-400">
                    <p>このページに学習記録はありません。</p>
                    <Link
                        href={studyRecords.first_page_url}
                        preserveState
                        className="text-zinc-100 underline hover:text-zinc-300"
                    >
                        1ページ目へ
                    </Link>
                </div>
            ) : (
                <>
                    <ul className="divide-y divide-zinc-800 rounded-md border border-zinc-800">
                        {studyRecords.data.map((record) => (
                            <li key={record.id} className="grid gap-1 px-4 py-3">
                                <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                                    <span className="font-medium break-all">{record.name}</span>
                                    <span className="text-sm whitespace-nowrap text-zinc-400">{record.studied_on}</span>
                                </div>
                                <div className="flex flex-wrap gap-x-4 text-sm text-zinc-400">
                                    <span>{record.category_name}</span>
                                    <span>{formatDuration(record.duration_minutes)}</span>
                                </div>
                                {record.memo && (
                                    <p className="text-sm whitespace-pre-wrap break-all text-zinc-300">{record.memo}</p>
                                )}
                                <div className="flex gap-4 text-sm">
                                    <Link
                                        href={`/study-records/${record.id}`}
                                        className="text-zinc-400 hover:text-zinc-100"
                                    >
                                        編集
                                    </Link>
                                    <Link
                                        href={`/study-records/${record.id}`}
                                        method="delete"
                                        as="button"
                                        onBefore={() => confirm(`「${record.name}」を削除しますか？`)}
                                        className="cursor-pointer text-red-400 hover:text-red-300"
                                    >
                                        削除
                                    </Link>
                                </div>
                            </li>
                        ))}
                    </ul>
                    <Pagination paginator={studyRecords} />
                </>
            )}
        </AppLayout>
    );
}
