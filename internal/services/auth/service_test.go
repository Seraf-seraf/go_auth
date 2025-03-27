package auth_test

import (
	"context"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	auth2 "gitlab.event-horizon.systems/serafim/gen-go/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/services/auth"
	"gitlab.event-horizon.systems/serafim/ritm-sso/internal/test_utils/feature"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"testing"
)

type AuthServiceTestSuite struct {
	suite.Suite
	testServer *feature.TestServer
	clientConn *grpc.ClientConn
}

func TestAuthServiceTestSuite(t *testing.T) {
	suite.Run(t, &AuthServiceTestSuite{})
}

func (s *AuthServiceTestSuite) SetupSuite() {
	t := s.T()
	s.testServer = feature.NewTestServer(t)
	s.testServer.Serve(t)

	s.clientConn = feature.NewTestClientConn(t)
}

func (s *AuthServiceTestSuite) TearDownSuite() {
	err := s.clientConn.Close()
	assert.NoError(s.T(), err)

	s.testServer.Close(s.T())
}

func (s *AuthServiceTestSuite) TestNewAuthService() {
	t := s.T()

	service := auth.NewService(nil, nil, nil)
	assert.IsType(t, &auth.Service{}, service)
}

func (s *AuthServiceTestSuite) TestRegister() {
	t := s.T()

	client := auth2.NewAuthClient(s.clientConn)

	req := &auth2.RegisterRequest{
		Email:    "testuser@example.com",
		Password: "password",
	}

	resp, err := client.Register(context.Background(), req)
	assert.NoError(t, err)
	assert.IsType(t, &auth2.TokenResponse{}, resp)
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)
}

func (s *AuthServiceTestSuite) TestRegister_withInvalidEmail() {
	t := s.T()

	client := auth2.NewAuthClient(s.clientConn)

	req := &auth2.RegisterRequest{
		Email:    "1m",
		Password: "password",
	}
	resp, err := client.Register(context.Background(), req)
	st, _ := status.FromError(err)

	assert.Equal(t, codes.InvalidArgument, st.Code())
	assert.Error(t, err)
	assert.Nil(t, resp)
}

func (s *AuthServiceTestSuite) TestRegister_whenEmailAlreadyExists() {
	t := s.T()

	client := auth2.NewAuthClient(s.clientConn)

	req := &auth2.RegisterRequest{
		Email:    "alreadyExists@example.com",
		Password: "password",
	}
	_, err := client.Register(context.Background(), req)
	assert.NoError(t, err)

	req = &auth2.RegisterRequest{
		Email:    "alreadyExists@example.com",
		Password: "password",
	}
	resp, err := client.Register(context.Background(), req)
	st, _ := status.FromError(err)

	assert.Equal(t, codes.AlreadyExists, st.Code())
	assert.Error(t, err)
	assert.Nil(t, resp)
}

func (s *AuthServiceTestSuite) TestLogin() {
	t := s.T()
	client := auth2.NewAuthClient(s.clientConn)

	reqRegister := &auth2.RegisterRequest{
		Email:    "testuserlogin@example.com",
		Password: "password",
	}
	_, _ = client.Register(context.Background(), reqRegister)

	reqLogin := &auth2.LoginRequest{
		Email:    "testuserlogin@example.com",
		Password: "password",
	}

	resp, err := client.Login(context.Background(), reqLogin)
	assert.NoError(t, err)
	assert.IsType(t, &auth2.TokenResponse{}, resp)
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)
}

func (s *AuthServiceTestSuite) TestLogin_withInvalidEmail() {
	t := s.T()

	client := auth2.NewAuthClient(s.clientConn)

	req := &auth2.LoginRequest{
		Email:    "1m",
		Password: "password",
	}

	resp, err := client.Login(context.Background(), req)
	st, _ := status.FromError(err)

	assert.Equal(t, codes.InvalidArgument, st.Code())
	assert.Error(t, err)
	assert.Nil(t, resp)
}

func (s *AuthServiceTestSuite) TestLogout() {
	t := s.T()
	client := auth2.NewAuthClient(s.clientConn)

	reqRegister := &auth2.RegisterRequest{
		Email:    "testuserlogout@example.com",
		Password: "password",
	}
	respRegister, _ := client.Register(context.Background(), reqRegister)

	refreshToken := respRegister.RefreshToken
	md := metadata.Pairs("Authorization", "Bearer "+refreshToken)
	ctx := metadata.NewOutgoingContext(context.Background(), md)

	respLogout, err := client.Logout(ctx, &auth2.LogoutRequest{})

	assert.NoError(t, err)
	assert.IsType(t, &auth2.LogoutResponse{}, respLogout)
	assert.Equal(t, "Выход выполнен", respLogout.Message)
}

func (s *AuthServiceTestSuite) TestLogout_whenInvalidToken() {
	t := s.T()
	client := auth2.NewAuthClient(s.clientConn)

	md := metadata.Pairs("Authorization", "BearerError 1231232")
	ctx := metadata.NewOutgoingContext(context.Background(), md)

	respLogout, err := client.Logout(ctx, &auth2.LogoutRequest{})
	st, _ := status.FromError(err)

	assert.Equal(t, codes.Unauthenticated, st.Code())
	assert.Error(t, err)
	assert.Nil(t, respLogout)
}

func (s *AuthServiceTestSuite) TestLogout_whenEmptyMetadata() {
	t := s.T()
	client := auth2.NewAuthClient(s.clientConn)

	respLogout, err := client.Logout(context.Background(), &auth2.LogoutRequest{})
	st, _ := status.FromError(err)

	assert.Equal(t, codes.Unauthenticated, st.Code())
	assert.Error(t, err)
	assert.Nil(t, respLogout)
}

func (s *AuthServiceTestSuite) TestRefreshAccessToken() {
	t := s.T()
	client := auth2.NewAuthClient(s.clientConn)

	reqRegister := &auth2.RegisterRequest{
		Email:    "testuserrefreshtokens@example.com",
		Password: "password",
	}
	respRegister, _ := client.Register(context.Background(), reqRegister)
	assert.IsType(t, &auth2.TokenResponse{}, respRegister)

	refreshToken := respRegister.RefreshToken
	md := metadata.Pairs("Authorization", "Bearer "+refreshToken)
	ctx := metadata.NewOutgoingContext(context.Background(), md)

	respRefreshAccessToken, err := client.RefreshAccessToken(ctx, &auth2.RefreshAccessTokenRequest{})

	assert.NoError(t, err)
	assert.IsType(t, &auth2.TokenResponse{}, respRefreshAccessToken)
	assert.NotEmpty(t, respRefreshAccessToken.AccessToken)
	assert.NotEmpty(t, respRefreshAccessToken.RefreshToken)
}

func (s *AuthServiceTestSuite) TestRefreshAccessToken_whenInvalidRefreshToken() {
	t := s.T()
	client := auth2.NewAuthClient(s.clientConn)

	md := metadata.Pairs("Authorization", "Bearer refreshToken")
	ctx := metadata.NewOutgoingContext(context.Background(), md)

	respRefreshAccessToken, err := client.RefreshAccessToken(ctx, &auth2.RefreshAccessTokenRequest{})
	st, _ := status.FromError(err)

	assert.Equal(t, codes.Unauthenticated, st.Code())
	assert.Error(t, err)
	assert.Nil(t, respRefreshAccessToken)
}

func (s *AuthServiceTestSuite) TestGenerateResetPasswordToken() {
	t := s.T()
	client := auth2.NewAuthClient(s.clientConn)

	md := metadata.Pairs("Authorization", "Bearer temptoken")
	ctx := metadata.NewOutgoingContext(context.Background(), md)

	res, err := client.GenerateResetPasswordToken(ctx, &auth2.GenerateResetPasswordTokenRequest{})

	assert.NoError(t, err)
	assert.NotNil(t, res.Message)
	assert.Equal(t, "unimplemented handler", res.Message)
}

func (s *AuthServiceTestSuite) TestGenerateResetPasswordToken_whenInvalidToken() {
	t := s.T()
	client := auth2.NewAuthClient(s.clientConn)

	res, err := client.GenerateResetPasswordToken(context.Background(), &auth2.GenerateResetPasswordTokenRequest{})
	st, _ := status.FromError(err)

	assert.Equal(t, codes.Unauthenticated, st.Code())
	assert.Error(t, err)
	assert.Nil(t, res)
}

func (s *AuthServiceTestSuite) TestResetPassword() {
	t := s.T()
	client := auth2.NewAuthClient(s.clientConn)

	md := metadata.Pairs("Authorization", "Bearer temptoken")
	ctx := metadata.NewOutgoingContext(context.Background(), md)

	res, err := client.ResetPassword(ctx, &auth2.ResetPasswordRequest{})

	assert.NoError(t, err)
	assert.NotNil(t, res.Message)
	assert.Equal(t, "unimplemented handler", res.Message)
}

func (s *AuthServiceTestSuite) TestResetPassword_whenInvalidToken() {
	t := s.T()
	client := auth2.NewAuthClient(s.clientConn)

	res, err := client.ResetPassword(context.Background(), &auth2.ResetPasswordRequest{})
	st, _ := status.FromError(err)

	assert.Equal(t, codes.Unauthenticated, st.Code())
	assert.Error(t, err)
	assert.Nil(t, res)
}

func (s *AuthServiceTestSuite) TestGetJWK() {
	t := s.T()
	client := auth2.NewAuthClient(s.clientConn)

	res, err := client.GetJWK(context.Background(), &auth2.GetJWKRequest{})
	assert.NoError(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, "RSA", res.Kty)
	assert.Equal(t, "RS256", res.Alg)
}
