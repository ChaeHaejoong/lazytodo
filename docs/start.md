# Start Component

![Start 목록](./images/calendar.png)

Calendar 화면 하단 왼쪽에 표시하는 3번 컴포넌트다. 시작일이 Calendar 커서 날짜와 일치하는 모든 할 일을 표시한다. 시작 시각이 있으면 제목과 `HH:MM ~`를 표시한다. 시작 시각이 비어 있으면 제목만 표시한다.

## 키 바인딩

- `j` / `k`로 목록 커서를 아래 / 위로 이동한다.
- `e`로 커서가 가리키는 할 일 하나를 [수정](./add-todo.md#기존-할-일-수정)한다.
- `Space`, `Esc`, `x`, `d`는 [Todo 목록과 같은 규칙](./todo.md#키-바인딩)을 현재 목록에 적용한다.
- `Enter`를 누르면 [Todo](./todo.md#calendar-목록에서-이동)로 포커스를 옮기고 현재 커서가 가리키는 할 일에 Todo 커서를 놓는다.
