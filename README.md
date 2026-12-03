# kurl

Ferramenta CLI em Go para extrair links (.js, .txt, .php, .json, .aspx)
de um site e salvar em arquivos separados por extensão.

## Instalação

### Via `go install` (recomendado)

```bash
go install github.com/Kass-Lopes/kurl@latest
```

Se uma extensão não tiver links, o arquivo correspondente é criado em [nome]-outros.txt.

## Flags

| Flag       | Padrão | Descrição                                  |
|------------|--------|--------------------------------------------|
| `-d`       | —      | URL alvo (obrigatório)                     |
| `-o`       | —      | Nome base do arquivo (obrigatório)         |
| `-depth`   | 0      | Profundidade (0 = só a página informada)   |
| `-timeout` | 20     | Timeout por requisição (segundos)          |

## Exemplos

    # Só a página inicial
    kurl -d https://google.com -o google.txt

    # Rastrear até 2 níveis
    ./kurl -d https://exemplo.com -o ex -depth 2
