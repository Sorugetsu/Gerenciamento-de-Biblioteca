package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ============================================
// DEFININDO STRUCT LIVRO
// ============================================

type Livro struct {
	Titulo     string
	Autor      string
	Ano        int
	Disponivel bool
}

// ============================================
// FUNÇÕES AUXILIARES
// ============================================

func lerTexto(mensagem string) string {
	fmt.Print(mensagem)
	leitor := bufio.NewReader(os.Stdin)
	texto, _ := leitor.ReadString('\n')
	return strings.TrimSpace(texto)
}

func lerInteiro(mensagem string) int {
	texto := lerTexto(mensagem)
	numero, _ := strconv.ParseInt(texto, 10, 64)
	return int(numero)
}

// ============================================
// FUNÇÃO PARA CADASTRAR LIVRO
// ============================================

func cadastrarLivro() Livro {
	fmt.Println("\n========================================")
	fmt.Println("📚 CADASTRO DE LIVRO")
	fmt.Println("========================================")

	// Lê dados básicos
	titulo := lerTexto("Título: ")
	autor := lerTexto("Autor: ")
	ano := lerInteiro("Ano de publicação: ")

	// Cria struct do livro (começa INDISPONÍVEL)
	livro := Livro{
		Titulo:     titulo,
		Autor:      autor,
		Ano:        ano,
		Disponivel: false, // Livro começa indisponível
	}

	fmt.Println("✅ Livro cadastrado com sucesso!")
	fmt.Println("💡 Use a opção 4 para torná-lo disponível.")
	return livro
}

// ============================================
// FUNÇÃO PARA LISTAR LIVROS
// ============================================

func listarLivros(livros []Livro) {
	if len(livros) == 0 {
		fmt.Println("\n❌ Nenhum livro cadastrado ainda.")
		return
	}

	fmt.Println("\n========================================")
	fmt.Println("📋 LISTA DE LIVROS")
	fmt.Println("========================================")

	for i, livro := range livros {
		fmt.Printf("\n%d. %s\n", i+1, livro.Titulo)
		fmt.Printf("   Autor: %s\n", livro.Autor)
		fmt.Printf("   Ano: %d\n", livro.Ano)

		// Status com ícones
		if livro.Disponivel {
			fmt.Println("   Status: ✅ Disponível")
		} else {
			fmt.Println("   Status: ❌ Indisponível")
		}
	}

	fmt.Println("========================================")
}

// ============================================
// FUNÇÃO PARA BUSCAR LIVRO
// ============================================

func buscarLivro(livros []Livro, titulo string) {
	encontrado := false

	for _, livro := range livros {
		// Compara ignorando maiúsculas/minúsculas
		if strings.EqualFold(livro.Titulo, titulo) {
			fmt.Println("\n========================================")
			fmt.Println("✅ LIVRO ENCONTRADO")
			fmt.Println("========================================")
			fmt.Printf("Título: %s\n", livro.Titulo)
			fmt.Printf("Autor: %s\n", livro.Autor)
			fmt.Printf("Ano: %d\n", livro.Ano)

			if livro.Disponivel {
				fmt.Println("Status: ✅ Disponível")
			} else {
				fmt.Println("Status: ❌ Indisponível")
			}
			fmt.Println("========================================")

			encontrado = true
			break
		}
	}

	if !encontrado {
		fmt.Println("\n❌ Livro não encontrado.")
	}
}

// ============================================
// FUNÇÃO PARA ALTERAR DISPONIBILIDADE
// ============================================

func alterarDisponibilidade(livros []Livro) {
	if len(livros) == 0 {
		fmt.Println("\n❌ Nenhum livro cadastrado ainda.")
		return
	}

	fmt.Println("\n========================================")
	fmt.Println("🔄 ALTERAR DISPONIBILIDADE")
	fmt.Println("========================================")

	// Mostrar livros com índices e status atual
	for i, livro := range livros {
		status := "❌ Indisponível"
		if livro.Disponivel {
			status = "✅ Disponível"
		}
		fmt.Printf("%d. %s - %s\n", i+1, livro.Titulo, status)
	}

	fmt.Println("========================================")

	// Perguntar qual livro alterar
	indice := lerInteiro("Número do livro para alterar (0 para cancelar): ")

	// Opção de cancelar
	if indice == 0 {
		fmt.Println("⚠️ Operação cancelada.")
		return
	}

	// Validar índice
	if indice < 1 || indice > len(livros) {
		fmt.Println("❌ Número inválido!")
		return
	}

	// Alternar disponibilidade
	// Se era true vira false, se era false vira true
	livros[indice-1].Disponivel = !livros[indice-1].Disponivel

	// Mostrar resultado
	fmt.Println("\n========================================")
	if livros[indice-1].Disponivel {
		fmt.Printf("✅ '%s' marcado como DISPONÍVEL!\n", livros[indice-1].Titulo)
	} else {
		fmt.Printf("❌ '%s' marcado como INDISPONÍVEL!\n", livros[indice-1].Titulo)
	}
	fmt.Println("========================================")
}

// ============================================
// FUNÇÃO PARA ESTATÍSTICAS
// ============================================

func exibirEstatisticas(livros []Livro) {
	if len(livros) == 0 {
		fmt.Println("\n❌ Nenhum livro cadastrado ainda.")
		return
	}

	disponivel := 0
	indisponivel := 0

	// Contar livros disponíveis e indisponíveis
	for _, livro := range livros {
		if livro.Disponivel {
			disponivel++
		} else {
			indisponivel++
		}
	}

	// Exibir estatísticas
	fmt.Println("\n========================================")
	fmt.Println("📊 ESTATÍSTICAS DA BIBLIOTECA")
	fmt.Println("========================================")
	fmt.Printf("✅ Disponíveis: %d \n", disponivel)
	fmt.Printf("❌ Indisponíveis: %d \n", indisponivel)
	fmt.Println("========================================")
}

// ============================================
// FUNÇÃO PARA EXIBIR MENU
// ============================================

func exibirMenu() {
	fmt.Println("\n========================================")
	fmt.Println("📚 SISTEMA DE GERENCIAMENTO DE BIBLIOTECA")
	fmt.Println("========================================")
	fmt.Println("1. 📝 Cadastrar livro")
	fmt.Println("2. 📋 Listar todos os livros")
	fmt.Println("3. 🔍 Buscar livro")
	fmt.Println("4. 🔄 Alterar disponibilidade")
	fmt.Println("5. 📊 Estatísticas")
	fmt.Println("6. 🚪 Sair")
	fmt.Println("========================================")
}

// ============================================
// FUNÇÃO MAIN
// ============================================

func main() {
	// Slice para guardar todos os livros
	var livros []Livro

	// Mensagem de boas-vindas
	fmt.Println("========================================")
	fmt.Println("   BEM-VINDO AO SISTEMA DE BIBLIOTECA")
	fmt.Println("========================================")

	// Loop infinito do menu
	for {
		exibirMenu()
		opcao := lerInteiro("Escolha uma opção: ")

		switch opcao {
		case 1:
			// Cadastrar livro
			livro := cadastrarLivro()
			livros = append(livros, livro)

		case 2:
			// Listar todos os livros
			listarLivros(livros)

		case 3:
			// Buscar livro
			titulo := lerTexto("\nDigite o título do livro: ")
			buscarLivro(livros, titulo)

		case 4:
			// Alterar disponibilidade
			alterarDisponibilidade(livros)

		case 5:
			// Estatísticas
			exibirEstatisticas(livros)

		case 6:
			// Sair
			fmt.Println("\n========================================")
			fmt.Println("   OBRIGADO POR USAR O SISTEMA!")
			fmt.Println("========================================")
			fmt.Println("👋 Até logo!")
			return

		default:
			fmt.Println("\n❌ Opção inválida! Tente novamente.")
		}
	}
}
