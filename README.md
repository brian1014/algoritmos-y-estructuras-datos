<div align="center">

# 🧠 Algoritmos & Estructuras de Datos

### Implementaciones en Go · Python · TypeScript

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://golang.org/)
[![Python](https://img.shields.io/badge/Python-3.11+-3776AB?style=flat-square&logo=python&logoColor=white)](https://www.python.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.0+-3178C6?style=flat-square&logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Udemy](https://img.shields.io/badge/Basado%20en-Udemy-A435F0?style=flat-square&logo=udemy&logoColor=white)](https://www.udemy.com/course/algoritmos-estructuras-de-datos-y-entrevistas-programacion/)

</div>

---

## 📖 Sobre este repositorio

Este repositorio recopila mis implementaciones personales de los ejercicios del curso **[Algoritmos, Estructuras de Datos y Entrevistas de Programación](https://www.udemy.com/course/algoritmos-estructuras-de-datos-y-entrevistas-programacion/)** de **Daniel Blanco** en Udemy.

El curso original presenta los ejercicios resueltos en **Java**. En este repositorio, cada ejercicio ha sido replicado de forma independiente en tres lenguajes: **Go**, **Python** y **TypeScript**, manteniendo la lógica y el razonamiento algorítmico, pero adaptándose a los idiomas y convenciones propios de cada lenguaje.

El objetivo es doble: consolidar la comprensión de los conceptos fundamentales de la informática y ganar fluidez resolviendo problemas clásicos en múltiples lenguajes de programación.

---

## 🗂️ Estructura del proyecto

```
📦 root
├── src/
│   ├── golang/
│   │   └── src/
│   │       ├── 01-ArraysStringsHashTables/
│   │       ├── 02-LinkedLists/
│   │       ├── 03-StacksQueues/
│   │       ├── 04-Trees/
│   │       ├── 05-Graphs/
│   │       ├── 06-Heaps/
│   │       ├── 07-Tries/
│   │       ├── 08-Sorting/
│   │       ├── 09-Searching/
│   │       └── 10-DynamicProgramming/
│   ├── python/
│   │   └── src/
│   │       ├── 01-ArraysStringsHashTables/
│   │       ├── 02-LinkedLists/
│   │       ├── 03-StacksQueues/
│   │       ├── 04-Trees/
│   │       ├── 05-Graphs/
│   │       ├── 06-Heaps/
│   │       ├── 07-Tries/
│   │       ├── 08-Sorting/
│   │       ├── 09-Searching/
│   │       └── 10-DynamicProgramming/
│   └── typescript/
│       └── src/
│           ├── 01-ArraysStringsHashTables/
│           ├── 02-LinkedLists/
│           ├── 03-StacksQueues/
│           ├── 04-Trees/
│           ├── 05-Graphs/
│           ├── 06-Heaps/
│           ├── 07-Tries/
│           ├── 08-Sorting/
│           ├── 09-Searching/
│           └── 10-DynamicProgramming/
```

Cada carpeta de ejercicio contiene la solución en el lenguaje correspondiente. Los ejercicios son equivalentes entre los tres lenguajes, permitiendo una comparación directa de enfoques e implementaciones.

---

## 📚 Temario de ejercicios

| #   | Tema                                     | Descripción                                                                                |
| --- | ---------------------------------------- | ------------------------------------------------------------------------------------------ |
| 1   | **Arrays, Strings y Tablas Hash**        | Manipulación de colecciones, búsqueda eficiente y manejo de colisiones                     |
| 2   | **Listas Enlazadas**                     | Listas simples, dobles y circulares; operaciones de inserción, eliminación y reversión     |
| 3   | **Pilas y Colas**                        | Implementación con arreglos y listas; problemas clásicos de LIFO y FIFO                    |
| 4   | **Árboles**                              | Árboles binarios, BST, recorridos (inorder, preorder, postorder) y operaciones sobre nodos |
| 5   | **Grafos**                               | Representación con matriz y lista de adyacencia; BFS, DFS y detección de ciclos            |
| 6   | **Montículos (Heap)**                    | Min-heap, max-heap y su aplicación en colas de prioridad                                   |
| 7   | **Árboles de Prefijo (Tries)**           | Inserción, búsqueda y autocompletado sobre conjuntos de palabras                           |
| 8   | **Recursividad y Programación Dinámica** | Soluciones recursivas, memoización y tabulación para optimización de subproblemas          |
| 9   | **Algoritmos de Ordenación**             | Bubble, Selection, Insertion, Merge Sort, Quick Sort y más                                 |
| 10  | **Algoritmos de Búsqueda**               | Búsqueda lineal, binaria y sus variantes                                                   |

---

## 🚀 Cómo ejecutar los ejercicios

Cada ejercicio cuenta con su propio archivo de tests ubicado al mismo nivel que el código base. La estructura dentro de cada carpeta de ejercicio es la siguiente:

```
📁 _01_is_unique/
├── IsUnique.ts          ← implementación
└── IsUnique.test.ts     ← tests
```

Para ejecutar los tests de un ejercicio, navega a la carpeta del lenguaje correspondiente y usa el comando del framework de testing de cada uno:

### Go

```bash
cd src/golang/src/01-ArraysStringsHashTables/_01_is_unique
go test ./...
```

### Python

```bash
cd src/python/src/01-ArraysStringsHashTables/_01_is_unique
pytest
```

### TypeScript

```bash
cd src/typescript/src/01-ArraysStringsHashTables/_01_is_unique
bun test
```

---

## 🎓 Curso de referencia

> **Algoritmos, Estructuras de Datos y Entrevistas de Programación**
> Instructor: **Daniel Blanco**
> Plataforma: Udemy
> 🔗 [Ver curso en Udemy](https://www.udemy.com/course/algoritmos-estructuras-de-datos-y-entrevistas-programacion/)

El curso está orientado a quienes desean prepararse para entrevistas técnicas y reforzar sus bases en ciencias de la computación. El material original utiliza **Java** como lenguaje principal. Este repositorio extiende ese contenido con implementaciones alternativas en Go, Python y TypeScript.

---

## 🤝 Contribuciones

Este es un repositorio de aprendizaje personal, por lo que no se aceptan contribuciones externas en este momento. Sin embargo, si encuentras algún error o tienes alguna observación, eres bienvenido a abrir un _issue_.

---
