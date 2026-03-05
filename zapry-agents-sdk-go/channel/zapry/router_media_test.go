package zapry

import "testing"

func TestDispatch_RoutesPhotoMessageWithoutText(t *testing.T) {
	router := NewRouter()
	called := false
	router.AddMessage("private", func(agent *AgentAPI, update Update) {
		called = true
	})

	update := Update{
		Message: &Message{
			Chat:  &Chat{Type: "private"},
			Photo: []PhotoSize{{FileID: "file_1"}},
		},
	}

	if handled := router.Dispatch(nil, update); !handled {
		t.Fatalf("expected update handled")
	}
	if !called {
		t.Fatalf("expected message handler called")
	}
}

func TestDispatch_DoesNotRouteServiceMessage(t *testing.T) {
	router := NewRouter()
	called := false
	router.AddMessage("group", func(agent *AgentAPI, update Update) {
		called = true
	})

	update := Update{
		Message: &Message{
			Chat:         &Chat{Type: "group"},
			NewChatTitle: "new title",
		},
	}

	if handled := router.Dispatch(nil, update); handled {
		t.Fatalf("expected service update not handled")
	}
	if called {
		t.Fatalf("did not expect message handler called for service message")
	}
}

