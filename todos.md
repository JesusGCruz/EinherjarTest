# Pendientes de EINHERJARTest
> Módulo: Catalogo de Productos
> Fecha de edición: 24 de agosto 2026 - 13:05

## Limpieza para antes del miercoles 26 de agosto
- [ ] Separar completamente el modulo de auth
    + [ ] Agregar `withAuth` en el wire general
    + [ ] Descomentar los mw
- [ ] Documentar un poco
- [ ] Hacer funcionar lo que ya está (no agregar nada nuevo)

## Products
- [ ] Corregir (cambió la db) (otra vez 😈): 
    + [ ] List
    + [ ] Get
    + [ ] Update
    + [ ] Delete

## Images
- [ ] Agregar los métodos necesarios para insertar en la db
- [ ] Implementar `ImageDB` en las capas superiores a *repository*
- [ ] Cambiar el status a las imagenes ya guardadas.
- [ ] Agregar el tiempo de expiración de los urls generados.

## DB
- [x] Ya que *FK* de products --> images está al revés, un producto puede tener varías imágenes (de frente, de espalda, etc.) no solo **una** como se pensó inicialmente.
- [x] Agregar otro `id` para images, uno que referencie al objeto y otro al registro en la db.
- [ ] Investigar la query (`SELECT`) para listar los productos y ponerles todas sus images relacionadas.

## Auth
- [x] Como usar el módulo de auth
- [x] Como implementarlo
- [ ] Aprender JWT
- [ ] Implementar auth-jwt (bien)
- [ ] Corregir el error del orden de los mw

## Preguntas al Teach Lead
- Estructura del proyecto, dondé va el config, un config por módulo o uno general.
- Si la arquitectura que tengo ahorita está más o menos bien.
- Como voy a confirmar que la subida de un archivo a minio fue exitosa, comprobar que exista el objeto cuando el link expire o crear un segundo endpoint tipo `/confirm`.
- El bucket será privado, no? :p
- Dondé estarán los contenedores de PostgreSQL y MinIO?
- Como mantengo separado pero unido MinIO y la BD


