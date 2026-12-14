# Add Todo Modal Titlememo

![참고용 이미지](./images/add-todo-modals.png)

할 일을 추가하는 첫 단계다. Title과 Memo는 각각 둥근 테두리로 표시한다. Memo 테두리 바깥 아래에 단계 이름을 오른쪽 정렬하고 현재 단계를 강조한다.

## 키 바인딩

- `Tab`으로 Title과 Memo 사이를 이동한다.
- Normal과 Insert 모두에서 `Shift+Enter`를 누르면 다음 단계로 이동한다. 메모는 비워둘 수 있다. 제목이 비어 있으면 오류 모달을 표시하고 Title에 포커스한다.
- Insert에서 Memo를 편집할 때 `Enter`로 줄을 바꾼다.
![참고용 사진](./images/error.png)
에러 메시지: Enter a title to continue
