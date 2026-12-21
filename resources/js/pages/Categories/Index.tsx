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
