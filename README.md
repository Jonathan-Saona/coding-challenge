\# Technical Challenge - Matrix QR API



Solución al desafío técnico implementada con dos APIs RESTful que se comunican mediante HTTP.



\## Arquitectura



La solución está compuesta por dos APIs:



\- API Go + Fiber: Recibe una matriz rectangular, calcula su factorización QR y envía las matrices resultantes a la API Node.js.

\- API Node.js + Express: Recibe las matrices Q y R y calcula estadísticas sobre sus valores.



La solución está contenerizada utilizando Docker.



&#x20;                 Client

&#x20;                   |

&#x20;                   | HTTP POST

&#x20;                   v

&#x20;           +----------------+

&#x20;           |   Go API        |

&#x20;           |   Fiber :3000   |

&#x20;           +-------+---------+

&#x20;                   |

&#x20;                   | HTTP

&#x20;                   v

&#x20;           +----------------+

&#x20;           |   Node API      |

&#x20;           | Express :3001   |

&#x20;           +-------+---------+

&#x20;                   |

&#x20;                   v

&#x20;             Statistics



Tecnologías:

API Go

Go 1.26

Fiber

Factorización QR

HTTP Client

API Node.js

Node.js 24

Express.js

Cálculo de estadísticas

DevOps

Docker

Docker Compose

Funcionalidades

API Go



Las APIs estarán disponibles en:

* Go API: http://localhost:3000
* Node API: http://localhost:3001



Ejemplo de uso:

curl -X POST http://localhost:3000/matrix \\

\-H "Content-Type: application/json" \\

\-d "{\\"matrix\\":\[\[1,2],\[3,4]]}"



Respuesta:

{

&#x20; "q": \[

&#x20;   \[0.31622776601683794, 0.9486832980505138],

&#x20;   \[0.9486832980505138, -0.3162277660168383]

&#x20; ],

&#x20; "r": \[

&#x20;   \[3.1622776601683795, 4.427188724235731],

&#x20;   \[0, 0.6324555320336758]

&#x20; ],

&#x20; "statistics": {

&#x20;   "max": 4.427188724235731,

&#x20;   "min": -0.3162277660168383,

&#x20;   "average": 1.2649110640673518,

&#x20;   "sum": 10.119288512538814,

&#x20;   "diagonal": \[

&#x20;     false,

&#x20;     false

&#x20;   ]

&#x20; }

}



Comunicación entre APIs:

En desarrollo local, la API Go utiliza:

http://localhost:3001



Dentro de Docker Compose utiliza:

http://node-api:3001



La URL de Node.js se configura mediante la variable de entorno:

NODE\_API\_URL



