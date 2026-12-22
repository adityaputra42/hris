export type AuthUser = {
    id: number;
    name: string;
    email: string;
    is_active: boolean;
    must_change_password: boolean;
};

export type SharedProps = {
    name: string;
    auth: {
        user: AuthUser | null;
        permissions: Record<string, string>;
    };
};

export type PaginatorLink = {
    url: string | null;
    label: string;
    page?: number;
    active: boolean;
};

export type Paginated<T> = {
    data: T[];
    links: PaginatorLink[];
    from: number | null;
    to: number | null;
    total: number;
    current_page: number;
    last_page: number;
};

export type RoleOption = {
    id: number;
    code: string;
    name: string;
};
