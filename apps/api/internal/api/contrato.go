package api

// VersionContrato es la versión semántica de contracts/openapi.yaml (info.version). Es
// independiente de la versión del binario: cambia solo cuando cambia el contrato.
//   - Mayor: un cambio incompatible (oasdiff lo bloquea salvo excepción documentada).
//   - Menor: operaciones, campos o claims nuevos.
//   - Parche: descripciones o ejemplos.
//
// La CI falla si contracts/openapi.yaml cambia respecto de main sin subir esta versión, y el
// paquete @pingeso-ejecu/base-tecnica-ui la declara en contratoApi.version.
const VersionContrato = "1.2.0"
