# Multithreading CEP Lookup

Races two Brazilian postal code APIs and returns whichever responds first.

## APIs

- **BrasilAPI**: `https://brasilapi.com.br/api/cep/v1/{cep}`
- **ViaCEP**: `http://viacep.com.br/ws/{cep}/json/`

## Running

```bash
go run main.go 01310100
```

## Expected Output

```
API: BrasilAPI
cep: 01310100
state: SP
city: São Paulo
neighborhood: Bela Vista
street: Avenida Paulista
...
```

The program prints which API won the race followed by all address fields returned by that API. If neither API responds within 1 second, it prints a timeout message and exits with code 1.
