import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import AppLayout from '../layouts/AppLayout';
import { formatDuration } from '../lib/duration';

interface StudyTimeBase {
    start: string;
    end: string;
    previous: string;
    next: string | null;
    total_minutes: number;
}

interface WeeklyStudyTime extends StudyTimeBase {
    period: 'week';
    days: { date: string; minutes: number }[];
}

interface MonthlyStudyTime extends StudyTimeBase {
    period: 'month';
    weeks: { start: string; end: string; minutes: number }[];
}

type StudyTime = WeeklyStudyTime | MonthlyStudyTime;

interface Bar {
    key: string;
    minutes: number;
    label: ReactNode;
    description: string;
}

const periods = [
    { period: 'week', label: '週間' },
    { period: 'month', label: '月間' },
] as const;

const weekdays = ['日', '月', '火', '水', '木', '金', '土'];

function parseDate(value: string) {
    const [year, month, day] = value.split('-').map(Number);

    return { year, month, day, weekday: weekdays[new Date(Date.UTC(year, month - 1, day)).getUTCDay()] };
}

function periodUrl(period: StudyTime['period'], date: string | null) {
    return date === null ? `/?period=${period}` : `/?period=${period}&date=${date}`;
}

function heading(studyTime: StudyTime) {
    const start = parseDate(studyTime.start);
    if (studyTime.period === 'month') {
        return `${start.year}年${start.month}月`;
    }

    const end = parseDate(studyTime.end);
    return `${start.year}年${start.month}月${start.day}日〜${end.year}年${end.month}月${end.day}日`;
}

function bars(studyTime: StudyTime): Bar[] {
    if (studyTime.period === 'week') {
        return studyTime.days.map(({ date, minutes }) => {
            const d = parseDate(date);

            return {
                key: date,
                minutes,
                label: `${d.month}/${d.day} ${d.weekday}`,
                description: `${d.month}月${d.day}日（${d.weekday}） ${minutes}分`,
            };
        });
    }

    return studyTime.weeks.map(({ start, end, minutes }) => {
        const s = parseDate(start);
        const e = parseDate(end);
        if (start === end) {
            return {
                key: start,
                minutes,
                label: `${s.month}/${s.day}`,
                description: `${s.month}月${s.day}日 ${minutes}分`,
            };
        }

        return {
            key: start,
            minutes,
            label: (
                <>
                    <span className="block sm:inline">
                        {s.month}/{s.day}
                    </span>
                    <span className="block sm:inline">
                        〜{e.month}/{e.day}
                    </span>
                </>
            ),
            description: `${s.month}月${s.day}日〜${e.month}月${e.day}日 ${minutes}分`,
        };
    });
}

function BarDuration({ minutes }: { minutes: number }) {
    const hours = Math.floor(minutes / 60);
    const rest = minutes % 60;
    if (hours === 0 || rest === 0) {
        return formatDuration(minutes);
    }

    return (
        <>
            <span className="block sm:inline">{hours}時間</span>
            <span className="block sm:inline">{rest}分</span>
        </>
    );
}

function BarChart({ studyTime }: { studyTime: StudyTime }) {
    const items = bars(studyTime);
    const max = Math.max(...items.map((item) => item.minutes));

    return (
        <figure>
            <figcaption className="sr-only">
                {studyTime.period === 'week' ? '日ごとの学習時間' : '週ごとの学習時間'}
            </figcaption>
            <ol className="flex gap-2">
                {items.map((item) => (
                    <li key={item.key} className="flex min-w-0 flex-1 flex-col items-center gap-1 text-center text-xs">
                        <span className="sr-only">{item.description}</span>
                        <span
                            aria-hidden="true"
                            className="flex min-h-8 flex-col justify-end break-keep text-zinc-400 sm:block sm:min-h-0"
                        >
                            <BarDuration minutes={item.minutes} />
                        </span>
                        <div aria-hidden="true" className="flex h-48 w-full items-end">
                            <div
                                className="w-full rounded-t-sm bg-zinc-300"
                                style={{ height: max === 0 ? 0 : `${(item.minutes / max) * 100}%` }}
                            />
                        </div>
                        <span aria-hidden="true" className="border-t border-zinc-800 pt-1 text-zinc-400 self-stretch">
                            {item.label}
                        </span>
                    </li>
                ))}
            </ol>
        </figure>
    );
}

export default function Dashboard({ studyTime }: { studyTime: StudyTime }) {
    const unit = studyTime.period === 'week' ? '週' : '月';
    // 今の期間の初日を渡すと、切り替え先が今日を含まない週や月になることがあるため
    const switchDate = studyTime.next === null ? null : studyTime.start;

    return (
        <AppLayout title="ダッシュボード">
            <nav aria-label="集計期間" className="flex items-center gap-4 text-sm">
                {periods.map(({ period, label }) => (
                    <Link
                        key={period}
                        href={periodUrl(period, switchDate)}
                        aria-current={studyTime.period === period ? 'page' : undefined}
                        preserveScroll
                        only={['studyTime']}
                        className="text-zinc-400 underline-offset-4 hover:text-zinc-100 aria-[current=page]:font-semibold aria-[current=page]:text-zinc-100 aria-[current=page]:underline"
                    >
                        {label}
                    </Link>
                ))}
            </nav>

            <section aria-labelledby="study-time-heading" className="grid gap-4">
                <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                    <h2 id="study-time-heading" className="font-medium">
                        {heading(studyTime)}
                    </h2>
                    <p className="text-sm text-zinc-400">合計 {formatDuration(studyTime.total_minutes)}</p>
                </div>

                <BarChart studyTime={studyTime} />

                {studyTime.total_minutes === 0 && (
                    <div className="flex flex-wrap items-center gap-4 text-sm text-zinc-400">
                        <p>この期間の学習記録はありません。</p>
                        <Link href="/study-records" className="text-zinc-100 underline hover:text-zinc-300">
                            学習記録を登録
                        </Link>
                    </div>
                )}

                <div className="flex justify-between gap-4 text-sm">
                    <Link
                        href={periodUrl(studyTime.period, studyTime.previous)}
                        preserveScroll
                        only={['studyTime']}
                        className="text-zinc-400 hover:text-zinc-100"
                    >
                        前の{unit}
                    </Link>
                    {studyTime.next && (
                        <Link
                            href={periodUrl(studyTime.period, studyTime.next)}
                            preserveScroll
                            only={['studyTime']}
                            className="text-zinc-400 hover:text-zinc-100"
                        >
                            次の{unit}
                        </Link>
                    )}
                </div>
            </section>
        </AppLayout>
    );
}
