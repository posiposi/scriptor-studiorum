import { Form, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import AppLayout from '../../layouts/AppLayout';

interface Category {
    id: string;
    name: string;
}

interface Props {
    categories: Category[];
    today: string;
}

const inputClassName = 'rounded-md border border-zinc-600 bg-zinc-900 px-3 py-2 aria-invalid:border-red-400';

function Field({
    id,
    label,
    error,
    optional,
    children,
}: {
    id: string;
    label: string;
    error?: string;
    optional?: boolean;
    children: ReactNode;
}) {
    return (
        <div className="grid gap-1.5">
            <label htmlFor={id} className="text-sm font-medium">
                {label}
                {optional && <span className="ml-2 text-xs text-zinc-400">任意</span>}
            </label>
            {children}
            {error && (
                <p id={`${id}-error`} role="alert" className="text-sm text-red-400">
                    {error}
                </p>
            )}
        </div>
    );
}

function errorProps(id: string, error?: string) {
    return {
        'aria-invalid': Boolean(error),
        'aria-describedby': error ? `${id}-error` : undefined,
    };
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
                        <Field id="name" label="学習名" error={errors.name}>
                            <input
                                id="name"
                                type="text"
                                name="name"
                                autoComplete="off"
                                autoFocus
                                {...errorProps('name', errors.name)}
                                className={inputClassName}
                            />
                        </Field>

                        <Field id="studied_on" label="学習日" error={errors.studied_on}>
                            <input
                                id="studied_on"
                                type="date"
                                name="studied_on"
                                defaultValue={today}
                                min="1900-01-01"
                                max={today}
                                {...errorProps('studied_on', errors.studied_on)}
                                className={inputClassName}
                            />
                        </Field>

                        <Field id="duration_minutes" label="学習時間（分）" error={errors.duration_minutes}>
                            <input
                                id="duration_minutes"
                                type="number"
                                name="duration_minutes"
                                min={1}
                                max={1440}
                                step={1}
                                inputMode="numeric"
                                {...errorProps('duration_minutes', errors.duration_minutes)}
                                className={inputClassName}
                            />
                        </Field>

                        <Field id="category_id" label="分野" error={errors.category_id}>
                            <select
                                id="category_id"
                                name="category_id"
                                defaultValue=""
                                {...errorProps('category_id', errors.category_id)}
                                className={inputClassName}
                            >
                                <option value="">選択してください</option>
                                {categories.map((category) => (
                                    <option key={category.id} value={category.id}>
                                        {category.name}
                                    </option>
                                ))}
                            </select>
                        </Field>

                        <Field id="memo" label="メモ" error={errors.memo} optional>
                            <textarea
                                id="memo"
                                name="memo"
                                rows={5}
                                {...errorProps('memo', errors.memo)}
                                className={inputClassName}
                            />
                        </Field>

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
