package hw09structvalidator

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

type UserRole string

// Test the function on different structures and other types.
type (
	User struct {
		ID     string `json:"id" validate:"len:36"`
		Name   string
		Age    int             `validate:"min:18|max:50"`
		Email  string          `validate:"regexp:^\\w+@\\w+\\.\\w+$"`
		Role   UserRole        `validate:"in:admin,stuff"`
		Phones []string        `validate:"len:11"`
		meta   json.RawMessage //nolint:unused
	}

	App struct {
		Version string `validate:"len:5"`
	}

	Token struct {
		Header    []byte
		Payload   []byte
		Signature []byte
	}

	Response struct {
		Code int    `validate:"in:200,404,500"`
		Body string `json:"omitempty"`
	}

	AppUser struct {
		Version string `validate:"in:v1,v2"`
		App     App
		User    User
	}

	GroupCodes struct {
		Name  string
		Codes []int `validate:"min:1|max1000"`
	}
)

//nolint:funlen
func TestValidate(t *testing.T) {
	tests := []struct {
		in          any
		expectedErr error
	}{
		{
			in: User{
				ID:     "a0d61f83-e53d-4f6a-88ed-6bfdb95f072a",
				Name:   "Tom",
				Age:    23,
				Email:  "tombaker@example.com",
				Role:   "admin",
				Phones: []string{"12025550123"},
			},
			expectedErr: nil,
		},
		{
			in: &User{
				ID:     "a0d61f83-e53d-4f6a-88ed-6bfdb95f072a",
				Name:   "Tom",
				Age:    23,
				Email:  "tombaker@example.com",
				Role:   "admin",
				Phones: []string{"12025550123"},
			},
			expectedErr: nil,
		},
		{
			in: User{
				ID:     "a0d61f83-e53d-4f6a-88ed-6bfdb95f072",
				Name:   "Tom",
				Age:    23,
				Email:  "tombaker@example.com",
				Role:   "admin",
				Phones: []string{"12025550123"},
			},
			expectedErr: ErrStrValidation,
		},
		{
			in: User{
				ID:     "a0d61f83-e53d-4f6a-88ed-6bfdb95f072a",
				Name:   "Tom",
				Age:    17,
				Email:  "tombaker@example.com",
				Role:   "admin",
				Phones: []string{"12025550123"},
			},
			expectedErr: ErrIntValidation,
		},
		{
			in: User{
				ID:     "a0d61f83-e53d-4f6a-88ed-6bfdb95f072a",
				Name:   "Tom",
				Age:    23,
				Email:  "tombaker@example.com",
				Role:   "customer",
				Phones: []string{"12025550123"},
			},
			expectedErr: ErrStrValidation,
		},
		{
			in: User{
				ID:     "a0d61f83-e53d-4f6a-88ed-6bfdb95f072a",
				Name:   "Tom",
				Age:    23,
				Email:  "tombaker@example.com",
				Role:   "admin",
				Phones: []string{"1202555012"},
			},
			expectedErr: ErrStrValidation,
		},
		{
			in:          App{Version: "1.1.1"},
			expectedErr: nil,
		},
		{
			in:          App{Version: ""},
			expectedErr: ErrStrValidation,
		},
		{
			in:          Token{},
			expectedErr: nil,
		},
		{
			in: Response{
				Code: 200,
				Body: "{}",
			},
			expectedErr: nil,
		},
		{
			in: Response{
				Code: 0,
				Body: "{}",
			},
			expectedErr: ErrIntValidation,
		},
		{
			in: Response{
				Code: 200,
				Body: "{}",
			},
			expectedErr: nil,
		},
		{
			in: AppUser{
				Version: "v1",
				User: User{
					ID:     "a0d61f83-e53d-4f6a-88ed-6bfdb95f072a",
					Name:   "Tom",
					Age:    23,
					Email:  "tombaker@example.com",
					Role:   "admin",
					Phones: []string{"12025550123"},
				},
				App: App{Version: "1.1.1"},
			},
			expectedErr: nil,
		},
		{
			in: AppUser{
				Version: "v0",
				User: User{
					ID:     "a0d61f83-e53d-4f6a-88ed-6bfdb95f072a",
					Name:   "Tom",
					Age:    23,
					Email:  "tombaker@example.com",
					Role:   "admin",
					Phones: []string{"12025550123"},
				},
				App: App{Version: "1.1.1"},
			},
			expectedErr: ErrStrValidation,
		},
		{
			in: AppUser{
				Version: "v1",
				User: User{
					ID:     "a0d61f83-e53d-4f6a-88ed-6bfdb95f072a",
					Name:   "Tom",
					Age:    17,
					Email:  "tombaker@example.com",
					Role:   "admin",
					Phones: []string{"12025550123"},
				},
				App: App{Version: "1.1.1"},
			},
			expectedErr: ErrIntValidation,
		},
		{
			in: AppUser{
				Version: "v1",
				User: User{
					ID:     "a0d61f83-e53d-4f6a-88ed-6bfdb95f072a",
					Name:   "Tom",
					Age:    23,
					Email:  "tombaker@example.com",
					Role:   "admin",
					Phones: []string{"12025550123"},
				},
				App: App{Version: "1.1"},
			},
			expectedErr: ErrStrValidation,
		},
		{
			in: GroupCodes{
				Name:  "G-1",
				Codes: []int{1, 10, 28, 100, 999, 1000},
			},
			expectedErr: nil,
		},
		{
			in: GroupCodes{
				Name:  "G-1",
				Codes: []int{0, 10, 28, 100, 999, 1000},
			},
			expectedErr: ErrIntValidation,
		},
		{
			in: GroupCodes{
				Name:  "G-1",
				Codes: []int{1, 10, 28, 100, 1001},
			},
			expectedErr: nil,
		},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("case %d", i), func(t *testing.T) {
			t.Parallel()
			err := Validate(tt.in)
			if tt.expectedErr == nil {
				require.NoError(t, err)
			} else {
				require.NotNil(t, err)
				fmt.Println(err)
				actualError, ok := err.(ValidationErrors) //nolint:errorlint
				require.True(t, ok)
				require.Len(t, actualError, 1)
				require.ErrorIs(t, actualError[0].Err, tt.expectedErr)
			}
		})
	}
}
