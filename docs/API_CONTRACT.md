# Контракт API WageCalc

MVP API предоставляет frontend доступ к сохраненным расчетам. Backend является
каноническим источником результата: frontend может делать локальный предпросмотр,
но сохраненный расчет, история и итоговый вердикт должны приходить из REST API.

Базовый путь: `/api/v1`

Все запросы и ответы используют JSON, если явно не указано другое. Время
передается строкой в формате RFC3339. Денежные значения передаются строками с
двумя знаками после точки, например `"64902.00"`.

Периоды передаются только числами:

- `period.year`: год отчетного периода.
- `period.quarter`: номер квартала от `1` до `4`.
- `month_index`: номер месяца внутри квартала от `1` до `3`.

Преобразование `quarter` и `month_index` в человекочитаемые названия месяцев
выполняет frontend.

## Формат Ошибки

Все ошибки API возвращаются в одном формате:

```json
{
  "error": {
    "code": "INVALID_REQUEST",
    "message": "Некорректное тело запроса",
    "field": "employees[0].months[1].total_140"
  }
}
```

Поле `field` отсутствует, если ошибка не относится к конкретному полю запроса.

Основные коды ошибок:

- `INVALID_REQUEST`: некорректный JSON или ошибка HTTP-запроса.
- `VALIDATION_ERROR`: JSON корректный, но входные данные не прошли проверку.
- `NOT_FOUND`: расчет не найден.
- `METHOD_NOT_ALLOWED`: HTTP-метод не поддерживается.
- `INTERNAL_ERROR`: внутренняя ошибка сервера.

## Создать Расчет

`POST /api/v1/calculations`

Создает расчет, вызывает слой приложения, сохраняет снапшот и возвращает полный
результат.

Тело запроса:

```json
{
  "org_ref": "company-1",
  "period": {
    "year": 2026,
    "quarter": 3
  },
  "procedure_type": "OBTAIN",
  "threshold": {
    "value_rf": "61328.67",
    "value_region": "70000.00",
    "region_code": "77"
  },
  "employees": [
    {
      "employee_index": 1,
      "months": [
        {
          "month_index": 1,
          "total_140": "100000.00",
          "gph_160": "0"
        },
        {
          "month_index": 2,
          "total_140": "100000.00",
          "gph_160": "0"
        },
        {
          "month_index": 3,
          "total_140": "100000.00",
          "gph_160": "0"
        }
      ]
    },
    {
      "employee_index": 2,
      "months": [
        {
          "month_index": 1,
          "total_140": "90000.00",
          "gph_160": "10000.00"
        },
        {
          "month_index": 2,
          "total_140": "0",
          "gph_160": "0"
        },
        {
          "month_index": 3,
          "total_140": "110000.00",
          "gph_160": "10000.00"
        }
      ]
    }
  ]
}
```

Правила:

- `period.quarter` должен быть числом от `1` до `4`.
- У каждого сотрудника должно быть ровно 3 месяца.
- `month_index` должен быть числом от `1` до `3`.
- Пустое значение выплаты трактуется как `0`.
- Пустое значение планки трактуется как отсутствующая планка.
- API не принимает ФИО, СНИЛС и другие персональные данные сотрудников.

## Полный Ответ Расчета

`POST /api/v1/calculations` возвращает `201 Created`.

`GET /api/v1/calculations/{id}` возвращает `200 OK` с такой же структурой.

```json
{
  "id": "calculation-id",
  "input": {
    "org_ref": "company-1",
    "period": {
      "year": 2026,
      "quarter": 3
    },
    "procedure_type": "OBTAIN",
    "threshold": {
      "value_rf": "61328.67",
      "value_region": "70000.00",
      "region_code": "77"
    },
    "employees": [
      {
        "employee_index": 1,
        "months": [
          {
            "month_index": 1,
            "total_140": "100000.00",
            "gph_160": "0.00"
          },
          {
            "month_index": 2,
            "total_140": "100000.00",
            "gph_160": "0.00"
          },
          {
            "month_index": 3,
            "total_140": "100000.00",
            "gph_160": "0.00"
          }
        ]
      },
      {
        "employee_index": 2,
        "months": [
          {
            "month_index": 1,
            "total_140": "90000.00",
            "gph_160": "10000.00"
          },
          {
            "month_index": 2,
            "total_140": "0.00",
            "gph_160": "0.00"
          },
          {
            "month_index": 3,
            "total_140": "110000.00",
            "gph_160": "10000.00"
          }
        ]
      }
    ]
  },
  "result": {
    "threshold_period": {
      "year": 2026,
      "quarter": 2
    },
    "employee_month_results": [
      {
        "employee_index": 1,
        "month_index": 1,
        "labor_payment": "100000.00",
        "included_in_headcount": true
      },
      {
        "employee_index": 1,
        "month_index": 2,
        "labor_payment": "100000.00",
        "included_in_headcount": true
      },
      {
        "employee_index": 1,
        "month_index": 3,
        "labor_payment": "100000.00",
        "included_in_headcount": true
      },
      {
        "employee_index": 2,
        "month_index": 1,
        "labor_payment": "80000.00",
        "included_in_headcount": true
      },
      {
        "employee_index": 2,
        "month_index": 2,
        "labor_payment": "0.00",
        "included_in_headcount": false
      },
      {
        "employee_index": 2,
        "month_index": 3,
        "labor_payment": "100000.00",
        "included_in_headcount": true
      }
    ],
    "monthly_results": [
      {
        "month_index": 1,
        "labor_payment_sum": "180000.00",
        "headcount": 2,
        "average": "90000.00",
        "included_in_quarter_average": true
      },
      {
        "month_index": 2,
        "labor_payment_sum": "100000.00",
        "headcount": 1,
        "average": "100000.00",
        "included_in_quarter_average": true
      },
      {
        "month_index": 3,
        "labor_payment_sum": "200000.00",
        "headcount": 2,
        "average": "100000.00",
        "included_in_quarter_average": true
      }
    ],
    "quarter": {
      "months_with_payments": 3,
      "monthly_average_sum": "290000.00",
      "average": "96666.67"
    },
    "threshold": {
      "used": "61328.67",
      "source": "RF"
    },
    "comparison": {
      "delta": "35338.00",
      "delta_percent": "57.62",
      "verdict": "PASS"
    },
    "recommendation": {
      "type": "CAN_DECREASE",
      "salary_change_per_employee_per_month": "35338.00",
      "estimated_quarter_fund_change": "176690.00"
    },
    "warnings": [],
    "checked_at": "2026-07-06T12:00:00Z",
    "engine_version": "salary-criterion-v1"
  },
  "created_at": "2026-07-06T12:00:00Z",
  "updated_at": "2026-07-06T12:00:00Z"
}
```

### Лесенка Расчета В Детальном Ответе

Детальный ответ содержит все данные, из которых frontend может отрисовать
пошаговое решение без самостоятельного пересчета:

- `input.employees[].months[]`: исходные строки РСВ `140` и `160`.
- `result.employee_month_results[]`: результат шага `max(0, total_140 - gph_160)` по каждому сотруднику и месяцу.
- `result.monthly_results[]`: сумма трудовых выплат за месяц, численность, среднее и флаг участия месяца в квартальной средней.
- `result.quarter`: сумма месячных средних, количество месяцев с выплатами и итоговое среднее значение.
- `result.threshold`: только выбранная планка и ее источник; исходные значения планок уже есть в `input.threshold`.
- `result.comparison`: разница с выбранной планкой, процент разницы и вердикт.
- `result.recommendation`: готовые числа для рекомендации frontend.

Чтобы не дублировать данные:

- `total_140` и `gph_160` хранятся только в `input`.
- `period` хранится только в `input`; в `result` есть только `threshold_period`.
- исходные планки хранятся только в `input.threshold`; в `result.threshold` есть только примененная планка.
- итоговая средняя хранится в `result.quarter.average`; в `comparison` она не повторяется.
- примененная планка хранится в `result.threshold.used`; в `comparison` она не повторяется.

`recommendation.type` принимает значения:

- `CAN_DECREASE`: компания проходит аккредитацию, `delta > 0`; frontend может показать, на сколько теоретически можно снизить среднюю выплату без потери прохождения.
- `NEED_INCREASE`: компания не проходит аккредитацию, `delta < 0`; frontend может показать, на сколько нужно повысить среднюю выплату.
- `NO_THRESHOLD`: планка не задана, вердикт и рекомендация по прохождению не рассчитываются.

`comparison.verdict` является единственным полем для определения результата:

- `PASS`: компания проходит критерий аккредитации.
- `FAIL`: компания не проходит критерий аккредитации.
- `NO_THRESHOLD`: планка не задана, поэтому результат прохождения не определяется.

## Получить Список Расчетов

`GET /api/v1/calculations`

Возвращает список сохраненных расчетов для экрана истории.

Ответ `200 OK`:

```json
{
  "items": [
    {
      "id": "calculation-id",
      "org_ref": "company-1",
      "period": {
        "year": 2026,
        "quarter": 3
      },
      "procedure_type": "OBTAIN",
      "checked_at": "2026-07-06T12:00:00Z",
      "quarter_average": "96666.67",
      "verdict": "PASS",
      "created_at": "2026-07-06T12:00:00Z",
      "updated_at": "2026-07-06T12:00:00Z"
    }
  ]
}
```

Поля списка:

- `checked_at`: дата и время проверки, то есть момент расчета результата.
- `quarter_average`: итоговое среднее значение за квартал.
- `verdict`: строковый результат расчета: `PASS`, `FAIL` или `NO_THRESHOLD`.

## Получить Один Расчет

`GET /api/v1/calculations/{id}`

Возвращает сохраненный расчет со всеми исходными данными, планками, лесенкой
расчета, разницей с планкой и данными для рекомендации.

Ответ `200 OK`: структура описана в разделе "Полный Ответ Расчета".

## Удалить Расчет

`DELETE /api/v1/calculations/{id}`

Удаляет сохраненный расчет.

Ответ `204 No Content`.

## Зарезервированные Ручки

Эти ручки предусмотрены архитектурой, но не входят в первый проход MVP API:

- `POST /api/v1/calculations/evaluate`: расчет без сохранения.
- `PUT /api/v1/calculations/{id}`: обновление сохраненного расчета с пересчетом.
- `GET /api/v1/calculations/{id}/export`: экспорт сохраненного результата.
