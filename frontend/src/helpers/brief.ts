type Optional<T> = T | undefined
type DtoMapKey = 'string' | 'int' | string
type DtoGeneric = '[]' | 'map['
type DtoScalar = 'bool' | 'int' | 'string' | 'float' | 'bytes' | 'datetime'

export type ConstGroup = {
    name: string
    type: string
    position: Position
    values: Array<ConstGroupValue>
}

export interface ConstGroupValue {
    name: string
    description: string
    value: string
    position: Position
    consumers: Array<string>
    deprecated: Optional<Deprecated>
}

export interface Deprecated {
    since: Date
    comment?: string
}

export interface Position {
    line: number
    file: string
}

export type Dto = {
    name: string
    fields: Array<DtoField>
    consumers: Array<string>
    position: Position
}

export interface DtoField {
    name: string
    type: DtoFieldType
    consumers: Array<string>
    comment: Optional<string>
    position: Position
    constGroupName: Optional<string>
    constGroup: Optional<ConstGroup>
    deprecated: Optional<Deprecated>
    example: Optional<string>
    sensitive: Optional<string>
}

export interface DtoFieldType {
    isOptional: boolean
    generic: Optional<DtoGeneric> // arrays and maps are only available generics
    key: Optional<DtoMapKey>
    value: DtoScalar | string // string means name of another message
    representation: string // how type looking in a raw text
}

function isDtoScalar(value: string): value is DtoScalar {
    return ['bool', 'int', 'string', 'float', 'bytes', 'datetime'].includes(value)
}

function dtoToString(
    dto: Dto,
    dtoRegistry: Record<string, Dto>,
    constRegistry: Record<string, ConstGroup>,
    spaceCount = 8
) {
    const data: Array<string> = (dto?.fields || []).map((field) => {
        let value
        if (field.example) {
            value = field.example
        } else if (field.type.isOptional) {
            value = 'null'
        } else if (field.type.generic) {
            switch (field.type.generic) {
                case '[]':
                    value = '[]'
                    break
                case 'map[':
                    value = '{}'
                    break
            }
        } else if (isDtoScalar(field.type.value)) {
            // 'bool', 'int', 'string', 'float', 'bytes'
            switch (field.type.value) {
                case 'bool':
                    value = 'false'
                    break
                case 'int':
                case 'float':
                case 'bytes':
                    value = '0'
                    break
                case 'string':
                    value = `""`
                    break
            }
        } else if (isConstGroup(constRegistry, field.type.value)) {
            value = prepareConstValue(constRegistry, field.type.value)
        } else {
            value = dtoToString(
                dtoRegistry[field.type.value],
                dtoRegistry,
                constRegistry,
                spaceCount + 2
            )
        }
        return `${padLeft(spaceCount)}"${field.name}": ${value}`
    })

    return `{ \n ${data.join(`, \n`)} \n ${padLeft(spaceCount - 2)}}`
}

function padLeft(count: number, index = 0): string {
    return ` ` + (index < count ? padLeft(count, index + 1) : '')
}

function isConstGroup(constRegistry: Record<string, ConstGroup>, name: string): boolean {
    return constRegistry.hasOwnProperty(name)
}

function prepareConstValue(
    constRegistry: Record<string, ConstGroup>,
    name: string
): string {
    const constGroup = constRegistry[name]
    const constExample = constGroup.values[0]?.value || `unknown`
    if (constGroup.type === 'string') {
        return `"${constExample}"`
    } else {
        return constExample
    }
}

export const brief = {
    dtoToString,
}
