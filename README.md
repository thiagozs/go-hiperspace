# Starfield (go-hiperspace)

Pequeno projeto em Go usando Ebiten para simular um efeito de warp/"starfield".

![Startfield Hiperspace](./assets/starfield-hiperdrive.gif)

### Recursos

- Efeito de estrelas 3D em movimento
- Texto `HYPERDRIVE ENGAGED` / `HYPERDRIVE DISENGAGED` aparece uma vez nas transições
- Shader de bloom (arquivo `bloom.kage`)

### Requisitos

- Go 1.25+
- Dependências gerenciadas via `go.mod` (Ebiten, x/image)

### Como executar

No diretório do projeto:

```bash
go run main.go
```

ou compilar:

```bash
go build -o starfield .
./starfield
```

### Controles

- `W`: aumentar velocidade
- `S`: diminuir velocidade
- `Esc`: sair

### Notas

- O texto é gerado e centralizado dinamicamente; ele aparece apenas quando a velocidade cruza o limiar de engajar/desengajar e desaparece após completar a passagem.

### Licença

Este projeto é distribuído sob a Licença MIT. Consulte o arquivo [LICENSE](LICENSE) para obter detalhes.

## Autor

2026, Thiago Zilli Sarmento :heart:
