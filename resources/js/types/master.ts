export type MasterColumn = {
    key: string;
    label: string;
    type: 'text' | 'bool';
};

export type MasterResource = {
    title: string;
    singular: string;
    path: string;
    permission: string;
    columns: MasterColumn[] | null;
};

export type MasterOption = {
    value: number | string;
    label: string;
};

export type MasterField = {
    name: string;
    label: string;
    type: 'text' | 'textarea' | 'number' | 'date' | 'time' | 'weekdays' | 'select' | 'checkbox' | 'heading';
    hint?: string;
    options?: MasterOption[];
};

export type MasterValue = string | number | boolean | number[] | null;
