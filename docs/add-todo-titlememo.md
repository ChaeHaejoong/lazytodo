# Add Todo Modal Titlememo

![참고용 이미지](./images/add-todo-modals.png)

todo 를 추가하는 흐름을 위한 모달 중 첫번째 단계로 타이틆과 메모를 입력 받는다.

## 키 바인딩
tab: title과 memo를 왕복하는 toggle 버튼
enter: 현재 상태를 가지고 다음 단계로 넘어간다. 메모는 비워둘 수 있지만 title이 비어있다면 error 모달을 출력하고 title로 포커스한다.
![참고용 사진](./images/error.png)
에러 메시지: Enter a title to continue
