# Pendientes de EINHERJARTest
> Módulo: Catalogo de Productos
## Products
- [ ] Corregir el Update y Delete (cambió la db)

## Images
- [ ] Cambiar el status a las imagenes ya guardadas.
- [ ] Agregar el tiempo de expiración de los urls generados.
- [ ] 

## DB
- [ ] Ya que *FK* de products --> images está al revés, un producto puede tener varías imágenes (de frente, de espalda, etc.) no solo **una** como se pensó inicialmente.
- [ ] Agregar otro `id` para images, uno que referencie al objeto y otro al registro en la db.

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


