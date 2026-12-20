import { Form } from '@inertiajs/react';

interface Props {
    userName: string;
}

export default function Dashboard({ userName }: Props) {
    return (
        <div className="min-h-screen bg-zinc-950 text-zinc-100 scheme-dark">
            <header className="flex items-center justify-between gap-4 border-b border-zinc-800 bg-zinc-900 px-6 py-4">
                <h1 className="text-lg font-semibold">ダッシュボード</h1>

                <div className="flex items-center gap-4 text-sm">
                    <span>{userName}</span>
                    <Form action="/logout" method="delete">
                        <button
                            type="submit"
                            className="rounded-md border border-zinc-600 px-3 py-1.5 hover:bg-zinc-800"
                        >
                            ログアウト
                        </button>
                    </Form>
                </div>
            </header>
        </div>
    );
}
