# Changelog

Todas as mudanças visíveis ao usuário são registradas neste arquivo.

O formato segue [Keep a Changelog 1.1](https://keepachangelog.com/en/1.1.0/), e o projeto adota
[Semantic Versioning 2.0](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Diagnóstico do ambiente Lima: versão instalada, sistema, arquitetura e diretório de dados.
- Orientação de instalação, com base na documentação oficial, quando o Lima ou o QEMU estão
  ausentes, inacessíveis ou desatualizados.
- Lista das instâncias do Lima, com estado, recursos alocados e detalhes da instância selecionada.
- Atualização manual da lista, também pelo atalho Ctrl+R.
- Iniciar, desligar e reiniciar instâncias, com confirmação para desligar e reiniciar, tempo
  decorrido, aviso de demora e resultado confirmado pelo Lima.
- Exclusão de instâncias desligadas e não protegidas, confirmada pela digitação do nome. A
  aplicação nunca força a exclusão.
- Indicação de proteção contra exclusão e dos problemas reportados pelo Lima nos detalhes.
- Aviso quando a instância selecionada deixa de existir.
- Aviso ao fechar a janela com operações em andamento, que continuam sendo executadas pelo Lima.
- Uma única cópia da aplicação por usuário: abrir de novo traz a janela existente para frente.
- Nova verificação do ambiente quando o Lima é removido ou substituído com a aplicação aberta.
- Comando equivalente da CLI do Lima para cada ação, pronto para copiar.
- Área de solução de problemas, com o local do log e o diagnóstico da última falha.
- Atualização automática da lista, que reflete mudanças feitas pela CLI do Lima.
- Sistema operacional de cada instância: o tipo informado pelo Lima e, nas instâncias Linux em
  execução, a distribuição e a versão informadas pelo próprio sistema.
