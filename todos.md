# Pendientes de EINHERJARTest
> Módulo: Catalogo de Productos
> Fecha de edición: 24 de agosto 2026 - 15:05

## Limpieza para antes del miercoles 26 de agosto
- [x] Separar completamente el modulo de auth
    + [x] Agregar `withAuth` en el wire general
    + [x] Descomentar los mw
- [ ] Documentar un poco
- [ ] Hacer funcionar lo que ya está (no agregar nada nuevo)
- [ ] Limpiar los *todos* que quedarán innecesarios con la limpieza de service

## Intento de Unix
> Haz una sola cosa y hazla bien

- [ ] Se harán 3 services, no uno por repositorio, será uno por funcionalidad:
    + [x] products -> encargado de las operaciones de los productos (sin imagenes, solo su repo)
    + [ ] image -> encargado de las imagenes, utiliza los 3 repos
        - image_db -> para los datos de la imagen
        - image_sm -> para los urls de la imagen como tal
        - product -> para verificar si el producto al que será asignada la imagen existe
    + [ ] list -> tambien usa los 3 repos, pero será el encargado de unir las 3 consultas para listar todos los datos necesarios.

## Products
- [x] Corregir (cambió la db) (otra vez 😈): 
    + [x] List
    + [x] Get
    + [x] Update
    + [x] Delete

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
- Como mantengo separado pero unido MinIO y la BD (si la idea que estoy usando esta "bien").


