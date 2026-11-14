// Package fsplan es el vocabulario declarativo de las instalaciones de
// copysse: un Plan es una lista de operaciones (Put, PutTree,
// AppendMissingLines, MoveToBackup) con su política ante destinos existentes
// y su transformación; Result y Stats describen lo que hizo la ejecución, y
// ErrExists y ErrConflict son los errores de política que los llamantes
// distinguen con errors.Is.
//
// Es un paquete puro (solo biblioteca estándar, sin E/S): lo usan los puertos
// de app, present, contracttest y los adaptadores para describir *qué*
// instalar. El *cómo* (staging, respaldo, commit, rollback) está en
// infra/fsx, que ejecuta estos planes, y solo infra lo importa.
package fsplan
