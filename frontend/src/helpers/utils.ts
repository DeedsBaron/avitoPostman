export function Now(): string {
    return new Intl.DateTimeFormat('en-GB', {
        timeZone: 'Europe/Moscow',
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
    }).format(new Date())
}

export function splitByFirstOccurrence(input: string, delimiter: string): [string, string] | [string] {
    const index = input.indexOf(delimiter);

    if (index !== -1) {
        return [input.slice(0, index), input.slice(index + delimiter.length)];
    }

    return [input];
}
