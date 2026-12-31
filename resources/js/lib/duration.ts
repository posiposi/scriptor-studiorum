export function formatDuration(minutes: number) {
    const hours = Math.floor(minutes / 60);
    const rest = minutes % 60;
    if (hours === 0) {
        return `${rest}分`;
    }

    return rest === 0 ? `${hours}時間` : `${hours}時間${rest}分`;
}
