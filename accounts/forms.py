
from django import forms
from django.contrib.auth.forms import UserCreationForm

from .models import User


class CustomUserCreationForm(UserCreationForm):
    class Meta:
        model = User
        fields = [
            'username',
            'email',
            'role',
        ]

        widgets = {
            'username': forms.TextInput(attrs={
                'placeholder': 'Choose a username',
            }),
            'email': forms.EmailInput(attrs={
                'placeholder': 'Enter your email address',
            }),
            'role': forms.Select(),
        }
