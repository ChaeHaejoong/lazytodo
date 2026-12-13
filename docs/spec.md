## 컴포넌트

- 앱에서 사용하는 컴포넌트 제목, 테두리 디자인은 아래 사진을 참고한다.
  ![컴포넌트 디자인](./images/component-border.png)
- 각 컴포넌트는 위에 첨부한 사진처럼 번호를 가진다. 입력된 번호에 따라 해당 컴포넌트로 이동한다.
- 어떠한 상황에서도 1번 todo, 2번 calendar는 화면에 나타난다.
- 3번, 4번 컴포넌트는 1번 2번중 어떤 컴포넌트가 호버되었느냐에 따라 렌더링과 배치가 달라진다.

- [Todo Component](./todo.md) 1번 컴포넌트
- [Memo Component](./memo.md) 3번 컴포넌트

- [Calendar](./calendar.md) 2번 컴포넌트
- [Start](./start.md) 3번 컴포넌트
- [End](./end.md) 4번 컴포넌트

## 입력기

- 필요한 컴포넌트에서 vim의 insert, normal mode를 채용한다.
- 한국어, 일본어 등 영어가 아닌 언어권 사용자가 normal 모드로 나왔을 때 단축키 사용을 위해 명시적 입력기 상태 전환을 하지 않아야한다.
- insert -> normal 모드로 이동할 때 현재 입력기 상태를 저장한다.
- normal -> insert 모드로 이동할 때 저장된 입력기 상태를 가져온다.
- insert 모드로 전환이 가능한 컴포넌트에서만 insert 모드로 진입할 수 있다.

## 전역 단축키

- q: 프로그램 종료
