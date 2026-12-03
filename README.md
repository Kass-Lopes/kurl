# kurl

Ferramenta CLI em Go para extrair links (.js, .txt, .php, .json, .aspx)
de um site e salvar em arquivos separados por extensão.

## Build

    go build -o kurl main.go

## Uso

    ./kurl -d https://exemplo.com -o nome.txt

Isso gera (para cada extensão encontrada):

    nome-js.txt
    nome-txt.txt
    nome-php.txt
    nome-html.txt
    nome-aspx.txt

Se uma extensão não tiver links, o arquivo correspondente **não** é criado.

## Flags

| Flag       | Padrão | Descrição                                  |
|------------|--------|--------------------------------------------|
| `-d`       | —      | URL alvo (obrigatório)                     |
| `-o`       | —      | Nome base do arquivo (obrigatório)         |
| `-depth`   | 0      | Profundidade (0 = só a página informada)   |
| `-timeout` | 20     | Timeout por requisição (segundos)          |

## Exemplos

    # Só a página inicial
    ./kurl -d https://google.com -o google.txt

    # Rastrear até 2 níveis
    ./kurl -d https://exemplo.com -o ex -depth 2