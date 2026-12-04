
from django.urls import path
from django.contrib.auth import views as auth_views

from . import views

urlpatterns = [
    path('register/', views.register, name='register'),

    path(
        'login/',
        auth_views.LoginView.as_view(
            template_name='registration/login.html',
            redirect_authenticated_user=True
        ),
        name='login'
    ),

    path(
        'logout/',
        auth_views.LogoutView.as_view(
            next_page='home'
        ),
        name='logout'
    ),
    path(
        'dashboard/',
        views.owner_dashboard,
        name='dashboard'
    ),
    path(
        'dashboard/owner/',
        views.owner_dashboard,
        name='owner_dashboard'
    ),
]
