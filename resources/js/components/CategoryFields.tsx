interface Props {
    defaultName?: string;
    error?: string;
}

export default function CategoryFields({ defaultName, error }: Props) {
    return (
        <div className="grid gap-1.5">
            <label htmlFor="name" className="text-sm font-medium">
                カテゴリ名
            </label>
            <input
                id="name"
                type="text"
                name="name"
                defaultValue={defaultName}
                autoComplete="off"
                autoFocus
                aria-invalid={Boolean(error)}
                aria-describedby={error ? 'name-error' : undefined}
                className="rounded-md border border-zinc-600 bg-zinc-900 px-3 py-2 aria-invalid:border-red-400"
            />
            {error && (
                <p id="name-error" role="alert" className="text-sm text-red-400">
                    {error}
                </p>
            )}
        </div>
    );
}
