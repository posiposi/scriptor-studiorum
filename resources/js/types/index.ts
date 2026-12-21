export interface SharedProps {
    name: string;
    status: string | null;
    user: { name: string } | null;
    [key: string]: unknown;
}
