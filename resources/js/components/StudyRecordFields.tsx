import type { ReactNode } from 'react';

export interface CategoryOption {
    id: string;
    name: string;
}

export interface StudyRecordValues {
    name: string;
    studied_on: string;
    duration_minutes: number | '';
    category_id: string;
    memo: string;
}

interface Props {
    categories: CategoryOption[];
    today: string;
    defaults: StudyRecordValues;
    errors: Partial<Record<keyof StudyRecordValues, string>>;
}

const inputClassName =
    'w-full min-w-0 rounded-md border border-zinc-600 bg-zinc-900 px-3 py-2 aria-invalid:border-red-400';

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
        <div className="grid min-w-0 gap-1.5">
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

export default function StudyRecordFields({ categories, today, defaults, errors }: Props) {
    return (
        <>
            <Field id="name" label="学習名" error={errors.name}>
                <input
                    id="name"
                    type="text"
                    name="name"
                    defaultValue={defaults.name}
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
                    defaultValue={defaults.studied_on}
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
                    defaultValue={defaults.duration_minutes}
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
                    defaultValue={defaults.category_id}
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
                    defaultValue={defaults.memo}
                    {...errorProps('memo', errors.memo)}
                    className={inputClassName}
                />
            </Field>
        </>
    );
}
